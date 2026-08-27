package fml

import (
	"html"
	"regexp"
	"strings"
)

// allowedHTMLTags maps a lower-cased tag name to the attribute names it may carry.
// A nil slice means the tag is kept but stripped of all attributes.
var allowedHTMLTags = map[string][]string{
	"p": nil, "br": nil, "hr": nil,
	"strong": nil, "em": nil, "b": nil, "i": nil, "u": nil, "s": nil,
	"mark": nil, "small": nil, "sub": nil, "sup": nil, "code": nil, "pre": nil,
	"blockquote": nil,
	"h1":         nil, "h2": nil, "h3": nil, "h4": nil, "h5": nil, "h6": nil,
	"ul": nil, "ol": nil, "li": nil,
	"table": nil, "thead": nil, "tbody": nil, "tr": nil, "td": nil, "th": nil,
	"div":  {"class"},
	"span": {"class"},
	"a":    {"href", "title", "rel"},
	"img":  {"src", "alt", "title", "width", "height"},
}

var (
	scriptStyleRe = regexp.MustCompile(`(?is)<script\b[^>]*>.*?</script\s*>|<style\b[^>]*>.*?</style\s*>`)
	commentRe     = regexp.MustCompile(`(?s)<!--.*?-->`)
	tagRe         = regexp.MustCompile(`(?s)<(/?)([a-zA-Z][a-zA-Z0-9]*)((?:[^>"']|"[^"]*"|'[^']*')*)>`)
	attrRe        = regexp.MustCompile(`([a-zA-Z_:][-a-zA-Z0-9_:.]*)\s*=\s*(?:"([^"]*)"|'([^']*)')`)
)

// sanitize strips scripts, event handlers and unknown tags from raw HTML input
// using a small allowlist, so plain-HTML documents can be stored/rendered safely
// without pulling in an external sanitization library.
func sanitize(input string) string {
	s := scriptStyleRe.ReplaceAllString(input, "")
	s = commentRe.ReplaceAllString(s, "")

	var out strings.Builder
	last := 0
	for _, m := range tagRe.FindAllStringSubmatchIndex(s, -1) {
		out.WriteString(s[last:m[0]])
		last = m[1]

		closing := m[3] > m[2] && s[m[2]:m[3]] == "/"
		name := strings.ToLower(s[m[4]:m[5]])
		attrsRaw := s[m[6]:m[7]]

		allowed, ok := allowedHTMLTags[name]
		if !ok {
			continue // drop the tag markup but keep any surrounding text
		}
		if closing {
			out.WriteString("</" + name + ">")
			continue
		}
		out.WriteString("<" + name + sanitizeAttrs(attrsRaw, allowed) + ">")
	}
	out.WriteString(s[last:])
	return out.String()
}

func sanitizeAttrs(raw string, allowed []string) string {
	if len(allowed) == 0 {
		return ""
	}
	allowedSet := make(map[string]bool, len(allowed))
	for _, a := range allowed {
		allowedSet[a] = true
	}

	var b strings.Builder
	for _, m := range attrRe.FindAllStringSubmatch(raw, -1) {
		name := strings.ToLower(m[1])
		val := m[2]
		if val == "" {
			val = m[3]
		}
		if !allowedSet[name] {
			continue
		}
		if (name == "href" || name == "src") && unsafeURL(val) {
			continue
		}
		b.WriteString(" ")
		b.WriteString(name)
		b.WriteString(`="`)
		b.WriteString(html.EscapeString(val))
		b.WriteString(`"`)
	}
	return b.String()
}

// unsafeURL rejects script-executing URL schemes (javascript:, vbscript:, data:...html).
func unsafeURL(v string) bool {
	v = strings.ToLower(strings.TrimSpace(v))
	return strings.HasPrefix(v, "javascript:") ||
		strings.HasPrefix(v, "vbscript:") ||
		strings.HasPrefix(v, "data:text/html")
}
