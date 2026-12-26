package main

// The two copies of a drawing in an object: CDX (stream CONTENTS) and Reactio Draw's own (RDData). RDMark says which
// CONTENTS was written with this RDData: "1 sha256 <hash of CONTENTS>". A program that changes CONTENTS leaves the mark as
// it was: the hash no longer fits, and the drawing is then read from CONTENTS. index.html does the same (cdxNewer).
// Nothing here needs Windows: go test mark.go mark_test.go runs anywhere.

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
)

const (
	contentsName = "CONTENTS"
	markName     = "RDMark"
)

var markRe = regexp.MustCompile(`^1 sha256 ([0-9a-f]{64})\s*$`)

// the mark for these CONTENTS; none without them
func markOf(cdx []byte) []byte {
	if len(cdx) == 0 {
		return nil
	}
	h := sha256.Sum256(cdx)
	return []byte("1 sha256 " + hex.EncodeToString(h[:]))
}

// CONTENTS was changed after RDData was written. No mark, or one of a kind not known here: false (RDData is read)
func cdxNewer(kd, cdx, mark []byte) bool {
	m := markRe.FindSubmatch(mark)
	if len(kd) == 0 || len(cdx) == 0 || m == nil {
		return false
	}
	h := sha256.Sum256(cdx)
	return string(m[1]) != hex.EncodeToString(h[:])
}
