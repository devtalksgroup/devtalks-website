package markdown

import (
	"strings"
	"testing"
)

func TestUnsafeContent(t *testing.T) {
	out, err := Render("<script>alert(1)</script>\n\n[x](javascript:alert%281%29)\n\n**bold**")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "<script>") || strings.Contains(string(out), "href=\"javascript:") || !strings.Contains(string(out), "<strong>bold</strong>") {
		t.Fatalf("unexpected HTML: %s", out)
	}
}
