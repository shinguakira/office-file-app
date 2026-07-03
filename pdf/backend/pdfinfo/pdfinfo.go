// Package pdfinfo does best-effort metadata extraction from a PDF's raw bytes,
// using only the standard library.
//
// It reads the header version, the /Info dictionary (Title, Author, ...), and
// the page count. This works on uncompressed PDFs (like the bundled samples).
// For PDFs whose cross-reference table and objects live inside compressed
// object/xref streams (common in real-world files), fields that cannot be
// found are simply returned empty — the caller should treat every field as
// optional. Rendering never depends on this; the browser handles that.
package pdfinfo

import (
	"regexp"
	"strconv"
	"strings"
)

// Info is the extracted, best-effort metadata. Any field may be empty/zero if
// it could not be located (e.g. compressed PDF).
type Info struct {
	Version   string `json:"version"`
	Pages     int    `json:"pages"`
	Title     string `json:"title"`
	Author    string `json:"author"`
	Subject   string `json:"subject"`
	Creator   string `json:"creator"`
	Producer  string `json:"producer"`
	Created   string `json:"created"`
	SizeBytes int    `json:"sizeBytes"`
}

var (
	reVersion = regexp.MustCompile(`%PDF-(\d\.\d)`)
	reCount   = regexp.MustCompile(`/Count\s+(\d+)`)
	rePage    = regexp.MustCompile(`/Type\s*/Page[^s]`)
	reInfoRef = regexp.MustCompile(`/Info\s+(\d+)\s+\d+\s+R`)
	// PDF literal string body: any char except unescaped parens/backslash, or an escape.
	strBody = `((?:[^()\\]|\\.)*)`
)

// Extract returns best-effort metadata for the given PDF bytes.
func Extract(data []byte) Info {
	s := string(data)
	info := Info{SizeBytes: len(data)}

	if m := reVersion.FindStringSubmatch(s); m != nil {
		info.Version = m[1]
	}

	info.Pages = pageCount(s)

	// Prefer parsing fields from within the /Info object if we can locate it,
	// otherwise fall back to a whole-file scan.
	scope := infoObjectScope(s)
	info.Title = field(scope, "Title")
	info.Author = field(scope, "Author")
	info.Subject = field(scope, "Subject")
	info.Creator = field(scope, "Creator")
	info.Producer = field(scope, "Producer")
	info.Created = normalizeDate(field(scope, "CreationDate"))

	return info
}

// pageCount uses /Count from the page tree root when available, else counts
// leaf /Type /Page objects.
func pageCount(s string) int {
	best := 0
	for _, m := range reCount.FindAllStringSubmatch(s, -1) {
		if n, err := strconv.Atoi(m[1]); err == nil && n > best {
			best = n
		}
	}
	if best > 0 {
		return best
	}
	return len(rePage.FindAllString(s, -1))
}

// infoObjectScope returns the substring of the /Info object if it can be found,
// otherwise the whole document (so field() can still scan).
func infoObjectScope(s string) string {
	m := reInfoRef.FindStringSubmatch(s)
	if m == nil {
		return s
	}
	// Find "<objnum> 0 obj ... endobj".
	objRe, err := regexp.Compile(`(?s)\b` + regexp.QuoteMeta(m[1]) + `\s+0\s+obj(.*?)endobj`)
	if err != nil {
		return s
	}
	if om := objRe.FindStringSubmatch(s); om != nil {
		return om[1]
	}
	return s
}

// field extracts a PDF string value for /Key, unescaping literal-string escapes.
func field(scope, key string) string {
	re, err := regexp.Compile(`/` + key + `\s*\(` + strBody + `\)`)
	if err != nil {
		return ""
	}
	m := re.FindStringSubmatch(scope)
	if m == nil {
		return ""
	}
	return unescape(m[1])
}

func unescape(s string) string {
	r := strings.NewReplacer(`\(`, `(`, `\)`, `)`, `\\`, `\`, `\n`, "\n", `\r`, "\r", `\t`, "\t")
	return r.Replace(s)
}

// normalizeDate turns a PDF date "D:20260703000000Z" into "2026-07-03".
func normalizeDate(d string) string {
	d = strings.TrimPrefix(d, "D:")
	if len(d) < 8 {
		return d
	}
	return d[0:4] + "-" + d[4:6] + "-" + d[6:8]
}
