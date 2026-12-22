package evidence

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Every contract code must be documented in docs/evidence.md, and no code
// may repeat across facts, notes and gaps. The READMEs list every hypothesis.
func TestCodesDocumented(t *testing.T) {
	read := func(path ...string) string {
		data, err := os.ReadFile(filepath.Join(append([]string{"..", ".."}, path...)...))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	doc := read("docs", "evidence.md")
	for _, name := range []string{"README.md", "README.pt-BR.md"} {
		readme := read(name)
		for _, c := range Codes["findings"] {
			if !strings.Contains(readme, "| `"+c+"` |") {
				t.Errorf("hypothesis %s is not in the table of %s", c, name)
			}
		}
	}
	seen := map[string]string{}
	for group, codes := range Codes {
		for _, c := range codes {
			if g, ok := seen[c]; ok {
				t.Errorf("code %s repeated in %s and %s", c, g, group)
			}
			seen[c] = group
			if !strings.Contains(doc, "| `"+c+"` |") {
				t.Errorf("code %s (%s) is not in the docs/evidence.md table", c, group)
			}
		}
	}
}
