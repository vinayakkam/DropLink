package files

import (
	"strings"
)

// Portable rewrites a slash-separated relative path so every segment is a
// legal file name on Windows, Linux and macOS alike.
//
// Linux allows names Windows cannot store: `a:b.txt`, `what?.txt`,
// `notes.` (trailing dot), `CON.txt`. A Linux sender used to refuse the
// whole transfer for one such name (CleanPath rejects ':' and '\'), and a
// Windows receiver failed to create the file. The sender now maps them to
// "_" equivalents; the receiver does the same for older senders.
func Portable(rel string) string {
	segs := strings.Split(rel, "/")
	for i, seg := range segs {
		segs[i] = portableSegment(seg)
	}
	return strings.Join(segs, "/")
}

func portableSegment(seg string) string {
	if seg == "" || seg == "." || seg == ".." {
		return seg // CleanPath rejects these; leave them for it to see
	}
	var b strings.Builder
	b.Grow(len(seg))
	for _, r := range seg {
		switch {
		case r < 0x20 || r == 0x7f, strings.ContainsRune(`<>:"\|?*`, r):
			b.WriteByte('_')
		default:
			b.WriteRune(r)
		}
	}
	s := b.String()
	// Windows drops trailing dots and spaces, so "a." and "a" would clash.
	trimmed := strings.TrimRight(s, ". ")
	if trimmed == "" {
		trimmed = "_"
	}
	if trimmed != s {
		s = trimmed + "_"
	}
	if reserved(s) {
		s = "_" + s
	}
	return s
}

// reserved reports device names Windows refuses as file names, with or
// without an extension: CON, PRN, AUX, NUL, COM1-9, LPT1-9.
func reserved(name string) bool {
	base, _, _ := strings.Cut(name, ".")
	base = strings.ToUpper(strings.TrimRight(base, " "))
	switch base {
	case "CON", "PRN", "AUX", "NUL":
		return true
	}
	if len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) {
		return base[3] >= '1' && base[3] <= '9'
	}
	return false
}
