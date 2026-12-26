package main

// go test mark.go mark_test.go (on any system)

import (
	"strings"
	"testing"
)

func TestMark(t *testing.T) {
	kd, cdx := []byte(`{"rd":1}`), []byte("abc")
	mark := markOf(cdx)
	/* the SHA-256 of "abc" (FIPS 180-4 example) */
	if string(mark) != "1 sha256 ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Fatalf("markOf(abc) = %q", mark)
	}
	if markOf(nil) != nil || markOf([]byte{}) != nil {
		t.Errorf("a mark without CONTENTS")
	}
	other := []byte("abd")
	for _, c := range []struct {
		what          string
		kd, cdx, mark []byte
		newer         bool
	}{
		{"as written", kd, cdx, mark, false},
		{"CONTENTS changed", kd, other, mark, true},
		{"CONTENTS changed, a line end after the mark", kd, other, append(append([]byte{}, mark...), '\r', '\n'), true},
		{"no mark", kd, other, nil, false},
		{"a later kind of mark", kd, other, []byte("2" + string(mark[1:])), false},
		{"a cut mark", kd, other, mark[:40], false},
		{"capital letters", kd, other, []byte("1 sha256 " + strings.ToUpper(string(mark[9:]))), false},
		{"no CONTENTS", kd, nil, mark, false},
		{"no RDData", nil, other, mark, false},
	} {
		if g := cdxNewer(c.kd, c.cdx, c.mark); g != c.newer {
			t.Errorf("%s: newer %v", c.what, g)
		}
	}
}
