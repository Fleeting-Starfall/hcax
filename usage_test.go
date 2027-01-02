package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

// The help text used to say text-mode decoding stays serial even after
// parallel CM decoding (v13 multi-frame archives) landed. The decoder runs on
// up to 4 cores without any flag, so keep the two in sync.
func TestUsageDoesNotClaimSerialDecode(t *testing.T) {
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	usage()
	w.Close()
	os.Stdout = old
	out, err := io.ReadAll(r)
	r.Close()
	if err != nil {
		t.Fatal(err)
	}
	text := string(out)
	if strings.Contains(text, "decode stays serial") {
		t.Fatalf("usage still claims text decoding is serial:\n%s", text)
	}
	if !strings.Contains(text, "decode") || !strings.Contains(text, "4 cores") {
		t.Fatalf("usage does not describe parallel text decoding:\n%s", text)
	}
}
