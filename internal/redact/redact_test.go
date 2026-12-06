package redact_test

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"net/url"
	"strings"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flowexec/flow/v2/internal/redact"
)

func TestRedact(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Redact Suite")
}

const secret = "s3cr3t-T0ken/value+x"

var _ = Describe("String", func() {
	BeforeEach(func() {
		redact.Reset()
		DeferCleanup(redact.Reset)
	})

	It("returns input unchanged when nothing is registered", func() {
		Expect(redact.String("token=" + secret)).To(Equal("token=" + secret))
	})

	It("refuses values shorter than the minimum", func() {
		Expect(redact.Add("SHORT", "abc")).To(BeFalse())
		Expect(redact.String("abc")).To(Equal("abc"))
	})

	DescribeTable("masks common encodings",
		func(encode func(string) string) {
			Expect(redact.Add("TOKEN", secret)).To(BeTrue())
			out := redact.String("before " + encode(secret) + " after")
			Expect(out).To(Equal("before " + redact.Mask + " after"))
			Expect(redact.Counts()).To(HaveKeyWithValue("TOKEN", 1))
		},
		Entry("raw", func(s string) string { return s }),
		Entry("base64", func(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }),
		Entry("base64 url", func(s string) string { return base64.URLEncoding.EncodeToString([]byte(s)) }),
		Entry("query escaped", url.QueryEscape),
		Entry("path escaped", url.PathEscape),
	)

	It("masks a value embedded in a longer base64 payload at any alignment", func() {
		Expect(redact.Add("TOKEN", secret)).To(BeTrue())
		for _, prefix := range []string{"u:", "us:", "use:"} {
			encoded := base64.StdEncoding.EncodeToString([]byte(prefix + secret))
			Expect(redact.String("Authorization: Basic " + encoded)).To(ContainSubstring(redact.Mask))
		}
	})

	It("masks each line of a multi-line value and its JSON-escaped form", func() {
		pem := "-----BEGIN KEY-----\nMIIabcdefghijklmnop\n-----END KEY-----\n"
		Expect(redact.Add("KEY", pem)).To(BeTrue())
		Expect(redact.String("line: MIIabcdefghijklmnop")).To(Equal("line: " + redact.Mask))
		Expect(redact.String(`{"key":"-----BEGIN KEY-----\nMIIabcdefghijklmnop\n-----END KEY-----\n"}`)).
			NotTo(ContainSubstring("MIIabcdefghijklmnop"))
	})

	It("prefers the longest overlapping value", func() {
		Expect(redact.Add("A", "abcd")).To(BeTrue())
		Expect(redact.Add("B", "abcdefgh")).To(BeTrue())
		Expect(redact.String("xabcdefghx")).To(Equal("x" + redact.Mask + "x"))
		Expect(redact.Counts()).To(HaveKeyWithValue("B", 1))
	})
})

var _ = Describe("Writer", func() {
	BeforeEach(func() {
		redact.Reset()
		DeferCleanup(redact.Reset)
	})

	It("passes output through untouched when nothing is registered", func() {
		var buf bytes.Buffer
		w := redact.NewWriter(&buf)
		_, _ = w.Write([]byte("hello"))
		Expect(buf.String()).To(Equal("hello"))
	})

	It("masks a value split across writes", func() {
		Expect(redact.Add("TOKEN", secret)).To(BeTrue())
		var buf bytes.Buffer
		w := redact.NewWriter(&buf)
		_, _ = w.Write([]byte("token=" + secret[:5]))
		Expect(buf.String()).To(Equal("token="))
		_, _ = w.Write([]byte(secret[5:] + "\n"))
		Expect(w.Flush()).To(Succeed())
		Expect(buf.String()).To(Equal("token=" + redact.Mask + "\n"))
	})

	It("does not hold back output that cannot start a secret", func() {
		Expect(redact.Add("TOKEN", secret)).To(BeTrue())
		var buf bytes.Buffer
		w := redact.NewWriter(&buf)
		_, _ = w.Write([]byte("Enter value: "))
		Expect(buf.String()).To(Equal("Enter value: "))
	})

	It("emits a held partial match on flush when it never completes", func() {
		Expect(redact.Add("TOKEN", secret)).To(BeTrue())
		var buf bytes.Buffer
		w := redact.NewWriter(&buf)
		_, _ = w.Write([]byte("x" + secret[:3]))
		Expect(w.Flush()).To(Succeed())
		Expect(buf.String()).To(Equal("x" + secret[:3]))
	})
})

func FuzzWriterSplits(f *testing.F) {
	f.Add("prefix ", " suffix", uint8(3), uint8(9))
	f.Add("", "", uint8(0), uint8(1))
	f.Fuzz(func(t *testing.T, before, after string, cut1, cut2 uint8) {
		redact.Reset()
		defer redact.Reset()
		if strings.Contains(before+after, "s3cr3t") {
			t.Skip()
		}
		redact.Add("TOKEN", secret)

		input := before + secret + after
		a, b := int(cut1)%(len(input)+1), int(cut2)%(len(input)+1)
		if a > b {
			a, b = b, a
		}
		var buf bytes.Buffer
		w := redact.NewWriter(&buf)
		for _, chunk := range []string{input[:a], input[a:b], input[b:]} {
			if _, err := w.Write([]byte(chunk)); err != nil {
				t.Fatal(err)
			}
		}
		if err := w.Flush(); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(buf.String(), secret) {
			t.Fatalf("secret leaked: %q", buf.String())
		}
		if !strings.Contains(buf.String(), redact.Mask) {
			t.Fatalf("secret not masked: %q", buf.String())
		}
	})
}

func BenchmarkWriter(b *testing.B) {
	line := []byte(strings.Repeat("ordinary build output with some numbers 12345 and paths /usr/bin ", 2) + "\n")
	for _, n := range []int{0, 5, 50} {
		b.Run(fmt.Sprintf("secrets=%d", n), func(b *testing.B) {
			redact.Reset()
			defer redact.Reset()
			for i := 0; i < n; i++ {
				redact.Add("S", strings.Repeat(string(rune('a'+i%26)), 8)+"-secret-"+strings.Repeat("z", i))
			}
			w := redact.NewWriter(io.Discard)
			b.SetBytes(int64(len(line)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_, _ = w.Write(line)
			}
		})
	}
}
