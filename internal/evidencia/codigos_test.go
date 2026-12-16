package evidencia

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Todo código do contrato precisa estar documentado em docs/evidencias.md, e
// nenhum código pode se repetir entre fatos, notas e lacunas.
func TestCodigosDocumentados(t *testing.T) {
	doc, err := os.ReadFile(filepath.Join("..", "..", "docs", "evidencias.md"))
	if err != nil {
		t.Fatal(err)
	}
	vistos := map[string]string{}
	for grupo, codigos := range Codigos {
		for _, c := range codigos {
			if g, ok := vistos[c]; ok {
				t.Errorf("código %s repetido em %s e %s", c, g, grupo)
			}
			vistos[c] = grupo
			if !strings.Contains(string(doc), "| `"+c+"` |") {
				t.Errorf("código %s (%s) não está na tabela de docs/evidencias.md", c, grupo)
			}
		}
	}
}
