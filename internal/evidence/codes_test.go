package evidence

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Every contract code must be documented in docs/evidence.md, and no code
// may repeat across facts, notes and gaps.
func TestCodesDocumented(t *testing.T) {
	doc, err := os.ReadFile(filepath.Join("..", "..", "docs", "evidence.md"))
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{}
	for group, codes := range Codes {
		for _, c := range codes {
			if g, ok := seen[c]; ok {
				t.Errorf("code %s repeated in %s and %s", c, g, group)
			}
			seen[c] = group
			if !strings.Contains(string(doc), "| `"+c+"` |") {
				t.Errorf("code %s (%s) is not in the docs/evidence.md table", c, group)
			}
		}
	}
}
