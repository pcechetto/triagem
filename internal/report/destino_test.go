package report

import "testing"

func TestAvisoDestino(t *testing.T) {
	const wsl = "Linux version 6.6.87.2-microsoft-standard-WSL2"
	casos := []struct {
		dir, kernel string
		avisa       bool
	}{
		{"/mnt/c/Users/pedro/triagem-out", wsl, true},
		{"/mnt/d", wsl, true},
		{"/home/pedro/triagem-out", wsl, false},
		{"/mnt/wsl/compartilhado", wsl, false}, // não é drive do Windows
		{"/mnt/c/Users/pedro/triagem-out", "Linux version 6.8.0-generic", false},
		{"/mnt/c/Users/pedro/triagem-out", "", false},
	}
	for _, c := range casos {
		if obtido := AvisoDestino(c.dir, c.kernel) != ""; obtido != c.avisa {
			t.Errorf("AvisoDestino(%q, %q): avisa=%v, esperado %v", c.dir, c.kernel, obtido, c.avisa)
		}
	}
}
