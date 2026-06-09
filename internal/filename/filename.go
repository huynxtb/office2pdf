// Package filename sanitizes filenames and builds the Content-Disposition header.
package filename

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

// badCharRe: characters NOT allowed in a filename — only letters (any
// language), digits, spaces, and `. _ ( ) -` are kept. Others become `_`.
var badCharRe = regexp.MustCompile(`[^\p{L}\p{N} ._()-]`)

// Sanitize cleans a filename: strips the path, replaces unsafe characters,
// and caps the length at 128 characters. Ensures the name is safe for both
// the filesystem and HTTP headers.
func Sanitize(s string) string {
	s = filepath.Base(s) // block path traversal (../../etc)
	s = badCharRe.ReplaceAllString(s, "_")
	s = strings.Trim(s, ". ")
	if len(s) > 128 {
		s = s[:128]
	}
	if s == "" {
		s = "converted"
	}
	return s
}

// ContentDisposition builds a header telling the browser to download the file
// with the given name. It sends two forms: filename= (ASCII, for old clients)
// and filename*= (UTF-8, per RFC 5987 — preserves Vietnamese/Japanese).
func ContentDisposition(base string) string {
	return fmt.Sprintf(`attachment; filename="%s.pdf"; filename*=UTF-8''%s.pdf`,
		asciiFallback(base), urlEscape(base))
}

// asciiFallback replaces non-ASCII characters with `_` for the legacy
// filename= parameter.
func asciiFallback(s string) string {
	var sb strings.Builder
	for _, r := range s {
		if r < 0x20 || r > 0x7e || r == '"' || r == '\\' {
			sb.WriteByte('_')
		} else {
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

// urlEscape percent-encodes a UTF-8 string for the filename*= parameter (RFC 5987).
func urlEscape(s string) string {
	const hexDigits = "0123456789ABCDEF"
	var sb strings.Builder
	for _, b := range []byte(s) {
		switch {
		case b >= 'a' && b <= 'z', b >= 'A' && b <= 'Z', b >= '0' && b <= '9',
			b == '-', b == '.', b == '_', b == '~':
			sb.WriteByte(b)
		default:
			sb.WriteByte('%')
			sb.WriteByte(hexDigits[b>>4])
			sb.WriteByte(hexDigits[b&0x0f])
		}
	}
	return sb.String()
}
