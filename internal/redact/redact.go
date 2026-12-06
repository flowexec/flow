// Package redact masks known secret values in output before it reaches the terminal, the log
// archive, or the run history. Values live only in this process's memory and are never persisted.
package redact

import (
	"encoding/base64"
	"encoding/json"
	"maps"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
)

const (
	// Mask replaces every masked occurrence.
	Mask = "****"
	// MinLength is the shortest value that is masked; shorter ones would mangle ordinary output.
	MinLength = 4
	// minEmbeddedLength bounds the base64 fragments matched inside longer encoded values, which
	// are only distinctive when long enough.
	minEmbeddedLength = 6
)

var global = newRegistry()

// Add registers a secret value, with name (an env key or secret ref, never the value) used only
// for reporting. It returns false when the value is too short to mask.
func Add(name, value string) bool { return global.add(name, value) }

// String returns s with every registered value masked.
func String(s string) string { return global.redact(s) }

// Counts returns how many occurrences were masked so far, keyed by the registered name.
func Counts() map[string]int { return global.counts() }

// Total returns how many occurrences were masked so far.
func Total() int {
	total := 0
	for _, n := range global.counts() {
		total += n
	}
	return total
}

// Reset clears every registered value and count.
func Reset() { global.reset() }

type registry struct {
	mu      sync.Mutex
	names   map[string]string // pattern -> name
	matcher atomic.Pointer[matcher]

	hitsMu sync.Mutex
	hits   map[string]int
}

func newRegistry() *registry {
	return &registry{names: map[string]string{}, hits: map[string]int{}}
}

func (r *registry) add(name, value string) bool {
	if len(value) < MinLength {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	changed := false
	for _, p := range variants(value) {
		if _, ok := r.names[p]; !ok {
			r.names[p] = name
			changed = true
		}
	}
	if changed {
		r.matcher.Store(newMatcher(r.names))
	}
	return true
}

func (r *registry) reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.names = map[string]string{}
	r.matcher.Store(nil)
	r.hitsMu.Lock()
	r.hits = map[string]int{}
	r.hitsMu.Unlock()
}

func (r *registry) redact(s string) string {
	m := r.matcher.Load()
	if m == nil {
		return s
	}
	out, _ := m.replace(s, false, r.record)
	return out
}

func (r *registry) record(name string) {
	r.hitsMu.Lock()
	r.hits[name]++
	r.hitsMu.Unlock()
}

func (r *registry) counts() map[string]int {
	r.hitsMu.Lock()
	defer r.hitsMu.Unlock()
	return maps.Clone(r.hits)
}

// variants returns the forms a value commonly takes in output: as-is, trimmed, line by line,
// base64 (standalone or embedded in a longer encoded value), URL-escaped, and JSON-escaped.
func variants(value string) []string {
	set := map[string]struct{}{}
	add := func(v string, minLen int) {
		if len(v) >= minLen {
			set[v] = struct{}{}
		}
	}

	bases := []string{value}
	if trimmed := strings.TrimSpace(value); trimmed != value {
		bases = append(bases, trimmed)
	}
	for _, b := range bases {
		add(b, MinLength)
		for _, line := range strings.Split(b, "\n") {
			add(strings.TrimSpace(line), MinLength)
		}
		for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.URLEncoding} {
			add(enc.EncodeToString([]byte(b)), MinLength)
			for _, frag := range embeddedBase64(enc.WithPadding(base64.NoPadding), b) {
				add(frag, minEmbeddedLength)
			}
		}
		add(url.QueryEscape(b), MinLength)
		add(url.PathEscape(b), MinLength)
		if j, err := json.Marshal(b); err == nil {
			add(string(j[1:len(j)-1]), MinLength)
		}
	}

	out := make([]string, 0, len(set))
	for v := range set {
		out = append(out, v)
	}
	return out
}

// embeddedBase64 returns, for each of the three byte alignments a value can have inside a longer
// encoded payload (e.g. "Basic base64(user:secret)"), the encoded characters that depend only on
// the value's own bytes.
func embeddedBase64(enc *base64.Encoding, value string) []string {
	frags := make([]string, 0, 3)
	for offset := 0; offset < 3; offset++ {
		padded := make([]byte, offset+len(value))
		copy(padded[offset:], value)
		encoded := enc.EncodeToString(padded)
		start := (8*offset + 5) / 6
		end := 8 * (offset + len(value)) / 6
		if start < end && end <= len(encoded) {
			frags = append(frags, encoded[start:end])
		}
	}
	return frags
}

// matcher is a byte trie over every registered pattern. Ordinary output usually fails at the
// root or one byte in, so scanning stays close to a plain copy.
type matcher struct {
	root [256]*node
}

type node struct {
	keys  []byte
	kids  []*node
	dense *[256]*node // replaces the linear scan on wide nodes
	name  string      // set when a pattern ends here
}

const denseThreshold = 8

func (n *node) child(b byte) *node {
	if n.dense != nil {
		return n.dense[b]
	}
	for i, k := range n.keys {
		if k == b {
			return n.kids[i]
		}
	}
	return nil
}

func newMatcher(names map[string]string) *matcher {
	m := &matcher{}
	for p, name := range names {
		n := m.root[p[0]]
		if n == nil {
			n = &node{}
			m.root[p[0]] = n
		}
		for i := 1; i < len(p); i++ {
			next := n.child(p[i])
			if next == nil {
				next = &node{}
				n.keys = append(n.keys, p[i])
				n.kids = append(n.kids, next)
			}
			n = next
		}
		n.name = name
	}
	for _, n := range m.root {
		densify(n)
	}
	return m
}

func densify(n *node) {
	if n == nil {
		return
	}
	if len(n.keys) > denseThreshold {
		n.dense = new([256]*node)
		for i, k := range n.keys {
			n.dense[k] = n.kids[i]
		}
	}
	for _, k := range n.kids {
		densify(k)
	}
}

// replace masks every match in s, preferring the longest pattern at each position. When stream is
// true and s ends partway into a pattern, those trailing bytes are not emitted: their start index
// is returned so the caller can hold them until more input arrives. Otherwise it returns len(s).
func (m *matcher) replace(s string, stream bool, onMatch func(name string)) (string, int) {
	var b strings.Builder
	last := 0
	for i := 0; i < len(s); {
		n := m.root[s[i]]
		if n == nil {
			i++
			continue
		}
		end, name := -1, ""
		if n.name != "" {
			end, name = i+1, n.name
		}
		j := i + 1
		for j < len(s) {
			if n = n.child(s[j]); n == nil {
				break
			}
			j++
			if n.name != "" {
				end, name = j, n.name
			}
		}
		// Input ran out inside the trie: a longer pattern may still complete, so emitting these
		// bytes, or masking a shorter pattern within them, could expose part of a secret.
		if stream && j == len(s) && n != nil && len(n.keys) > 0 {
			b.WriteString(s[last:i])
			return b.String(), i
		}
		if end < 0 {
			i++
			continue
		}
		b.WriteString(s[last:i])
		b.WriteString(Mask)
		onMatch(name)
		i, last = end, end
	}
	if last == 0 {
		return s, len(s)
	}
	b.WriteString(s[last:])
	return b.String(), len(s)
}
