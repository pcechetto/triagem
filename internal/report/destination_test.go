package report

import (
	"strings"
	"testing"

	"github.com/pcechetto/triagem/internal/i18n"
)

func TestDestinationWarning(t *testing.T) {
	const wsl = "Linux version 6.6.87.2-microsoft-standard-WSL2"
	cases := []struct {
		dir, kernel string
		warns       bool
	}{
		{"/mnt/c/Users/pedro/triagem-out", wsl, true},
		{"/mnt/d", wsl, true},
		{"/home/pedro/triagem-out", wsl, false},
		{"/mnt/wsl/compartilhado", wsl, false}, // não é drive do Windows
		{"/mnt/c/Users/pedro/triagem-out", "Linux version 6.8.0-generic", false},
		{"/mnt/c/Users/pedro/triagem-out", "", false},
	}
	for _, c := range cases {
		if got := DestinationWarning(c.dir, c.kernel, i18n.Printer{}) != ""; got != c.warns {
			t.Errorf("DestinationWarning(%q, %q): avisa=%v, esperado %v", c.dir, c.kernel, got, c.warns)
		}
	}
}

func TestDestinationWarningPortuguese(t *testing.T) {
	w := DestinationWarning("/mnt/c/x", "microsoft", i18n.New(i18n.Portuguese))
	if !strings.HasPrefix(w, "aviso: /mnt/c/x fica num drive do Windows") {
		t.Errorf("aviso em pt-BR: %q", w)
	}
}
