package evidence

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Every contract code must be documented in docs/evidencias.md, and no code
// may repeat across facts, notes and gaps.
func TestCodigosDocumentados(t *testing.T) {
	doc, err := os.ReadFile(filepath.Join("..", "..", "docs", "evidencias.md"))
	if err != nil {
		t.Fatal(err)
	}
	vistos := map[string]string{}
	for grupo, codigos := range Codes {
		for _, c := range codigos {
			if g, ok := vistos[c]; ok {
				t.Errorf("code %s repeated in %s and %s", c, g, grupo)
			}
			vistos[c] = grupo
			if !strings.Contains(string(doc), "| `"+c+"` |") {
				t.Errorf("code %s (%s) is not in the docs/evidencias.md table", c, grupo)
			}
		}
	}
}
