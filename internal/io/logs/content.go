package logs

import (
	"fmt"
	"regexp"
	"strings"
)

// ContentOptions controls how a record's log output is sliced for display.
// The operations apply in order — stream filter, grep filter, then tail, then byte cap —
// and each limit keeps the END of the log, since failures surface there.
type ContentOptions struct {
	// Stream keeps only lines from one output stream: StreamStderr or StreamStdout. Empty
	// means every line.
	Stream string
	// Tail limits output to the last N lines (applied after Grep). 0 means no line limit.
	Tail int
	// Grep keeps only lines matching this regular expression. Empty means no filter.
	Grep string
	// MaxBytes caps the returned content to the last N bytes, trimmed to a line
	// boundary where possible. 0 means no byte cap.
	MaxBytes int
}

// ContentResult is the outcome of slicing a record's raw log output.
type ContentResult struct {
	Content       string
	TotalLines    int  // lines in the raw log (before any filtering)
	ReturnedLines int  // lines in the returned content
	Truncated     bool // returned content omits part of the log due to the tail/byte limits
}

// ExtractContent applies the slicing options to a raw log string. With zero-valued
// options it returns the content unchanged. It is safe to call on partial logs from
// still-running executions — it simply operates on whatever has been written so far.
func ExtractContent(raw string, opts ContentOptions) (ContentResult, error) {
	var res ContentResult
	if raw == "" {
		return res, nil
	}

	// Split into lines without a trailing empty element from a final newline.
	lines := strings.Split(strings.TrimSuffix(raw, "\n"), "\n")
	res.TotalLines = len(lines)

	if opts.Stream != "" {
		if err := ValidateStream(opts.Stream); err != nil {
			return res, err
		}
		wantStderr := opts.Stream == StreamStderr
		kept := make([]string, 0, len(lines))
		for _, ln := range lines {
			if IsStderrLine(ln) == wantStderr {
				kept = append(kept, ln)
			}
		}
		lines = kept
	}

	if opts.Grep != "" {
		re, err := regexp.Compile(opts.Grep)
		if err != nil {
			return res, fmt.Errorf("invalid grep pattern %q: %w", opts.Grep, err)
		}
		matched := make([]string, 0, len(lines))
		for _, ln := range lines {
			if re.MatchString(ln) {
				matched = append(matched, ln)
			}
		}
		lines = matched
	}

	if opts.Tail > 0 && len(lines) > opts.Tail {
		lines = lines[len(lines)-opts.Tail:]
		res.Truncated = true
	}

	content := strings.Join(lines, "\n")

	if opts.MaxBytes > 0 && len(content) > opts.MaxBytes {
		// Keep the tail: trim from the front, advancing to the next line boundary
		// so the leading line isn't left mangled (unless there is no newline left).
		cut := len(content) - opts.MaxBytes
		if nl := strings.IndexByte(content[cut:], '\n'); nl >= 0 {
			cut += nl + 1
		}
		content = content[cut:]
		res.Truncated = true
	}

	res.Content = content
	if content != "" {
		res.ReturnedLines = strings.Count(content, "\n") + 1
	}
	return res, nil
}

// Stream names a run's output stream in the archived log's `stream` field.
const (
	StreamStdout = "stdout"
	StreamStderr = "stderr"
)

// streamStderrField is the logfmt field the logger appends last on lines a command wrote
// to stderr. Lines without a stream field are stdout or flow's own messages.
const streamStderrField = " stream=" + StreamStderr

// IsStderrLine reports whether an archived log line is one a command wrote to stderr.
func IsStderrLine(line string) bool {
	return strings.HasSuffix(line, streamStderrField)
}

// ValidateStream returns an error unless stream is StreamStdout or StreamStderr.
func ValidateStream(stream string) error {
	if stream != StreamStdout && stream != StreamStderr {
		return fmt.Errorf("invalid stream %q: must be %s or %s", stream, StreamStdout, StreamStderr)
	}
	return nil
}

// HideStreamField drops the trailing stream=stderr field from archived logfmt lines. The
// field tells machine readers a command's stderr apart from flow's own errors; human-readable
// views don't need it.
func HideStreamField(content string) string {
	if !strings.Contains(content, streamStderrField) {
		return content
	}
	lines := strings.Split(content, "\n")
	for i, ln := range lines {
		lines[i] = strings.TrimSuffix(ln, streamStderrField)
	}
	return strings.Join(lines, "\n")
}
