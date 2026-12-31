package gen

import (
	"bytes"
	"fmt"
	"html"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	gmhtml "github.com/yuin/goldmark/renderer/html"
)

const htmlDocCSS = `body { font-family: sans-serif; line-height: 1.5; max-width: 960px; margin: 2rem auto; padding: 0 1rem; color: #222; }
table { border-collapse: collapse; width: 100%; margin: 1rem 0; }
th, td { border: 1px solid #ccc; padding: 0.4rem 0.6rem; text-align: left; vertical-align: top; }
th { background: #f4f4f4; }
code { font-family: ui-monospace, monospace; background: #f4f4f4; padding: 0.1rem 0.3rem; }
pre { background: #f4f4f4; padding: 0.8rem; overflow: auto; }
a { color: #0645ad; }
`

var htmlDocMarkdown = goldmark.New(
	goldmark.WithExtensions(extension.Table),
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
	// Descriptions are HTML-escaped before conversion, so the remaining raw
	// HTML is the <br /> that keeps line breaks inside table cells.
	goldmark.WithRendererOptions(gmhtml.WithUnsafe()),
)

// convertMarkdownDocToHTML converts a generated Markdown document to an HTML
// fragment. Tables are rendered as HTML tables, and headings get ids that
// match the index and type links, e.g. #server and #my_schema.
func convertMarkdownDocToHTML(md []byte) ([]byte, error) {
	var buf bytes.Buffer
	ctx := parser.NewContext(parser.WithIDs(newDocHeadingIDs()))
	if err := htmlDocMarkdown.Convert(md, &buf, parser.WithContext(ctx)); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// wrapHTMLDocument wraps an HTML fragment in a page that can be opened in a
// browser or published as it is.
func wrapHTMLDocument(title string, body []byte) []byte {
	var buf bytes.Buffer
	buf.WriteString("<!DOCTYPE html>\n<html lang=\"en\">\n<head>\n")
	buf.WriteString("<meta charset=\"utf-8\">\n")
	buf.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	buf.WriteString("<title>")
	buf.WriteString(html.EscapeString(title))
	buf.WriteString("</title>\n<style>\n")
	buf.WriteString(htmlDocCSS)
	buf.WriteString("</style>\n</head>\n<body>\n")
	buf.Write(body)
	if len(body) == 0 || body[len(body)-1] != '\n' {
		buf.WriteByte('\n')
	}
	buf.WriteString("</body>\n</html>\n")
	return buf.Bytes()
}

// docHeadingIDs assigns heading ids with the same scheme as the Markdown
// index and type links: strings.ToLower of the heading text. Goldmark's
// default ids turn underscores into hyphens, which would break those links.
type docHeadingIDs struct {
	used map[string]bool
	n    map[string]int
}

func newDocHeadingIDs() parser.IDs {
	return &docHeadingIDs{
		used: map[string]bool{},
		n:    map[string]int{},
	}
}

func (s *docHeadingIDs) Generate(value []byte, kind ast.NodeKind) []byte {
	id := strings.ToLower(strings.TrimSpace(string(value)))
	if id == "" {
		if kind == ast.KindHeading {
			id = "heading"
		} else {
			id = "id"
		}
	}
	if _, ok := s.used[id]; !ok {
		s.used[id] = true
		return []byte(id)
	}
	for i := s.n[id] + 1; ; i++ {
		next := fmt.Sprintf("%s-%d", id, i)
		if _, ok := s.used[next]; !ok {
			s.used[next] = true
			s.n[id] = i
			return []byte(next)
		}
	}
}

func (s *docHeadingIDs) Put(value []byte) {
	s.used[strings.ToLower(string(value))] = true
}
