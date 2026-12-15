package markdown

import (
	"bytes"
	"html/template"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

var renderer = goldmark.New(goldmark.WithExtensions(extension.GFM))

func Render(body string) (template.HTML, error) {
	var b bytes.Buffer
	// Goldmark's safe default omits raw HTML and dangerous links.
	if err := renderer.Convert([]byte(body), &b); err != nil {
		return "", err
	}
	return template.HTML(b.String()), nil
}
