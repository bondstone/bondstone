package library

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strconv"
)

// Fingerprint gives the fingerprint of a component: sha256: and the SHA-256, in lowercase
// hexadecimal, of its files, taken in the byte order of their paths, each as its path, NUL,
// the length of its text in decimal, NUL and its text. The text of a file is its content
// without a byte-order mark and with CRLF and a lone CR replaced by LF. files are paths
// relative to the component's folder, with /; read gives a file's bytes.
// bondstone: REQ-CMP-004
func Fingerprint(files []string, read func(path string) ([]byte, error)) (string, error) {
	sorted := append([]string(nil), files...)
	sort.Strings(sorted)
	h := sha256.New()
	for _, path := range sorted {
		b, err := read(path)
		if err != nil {
			return "", err
		}
		b = bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF})
		b = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
		b = bytes.ReplaceAll(b, []byte("\r"), []byte("\n"))
		h.Write([]byte(path))
		h.Write([]byte{0})
		h.Write([]byte(strconv.Itoa(len(b))))
		h.Write([]byte{0})
		h.Write(b)
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil)), nil
}
