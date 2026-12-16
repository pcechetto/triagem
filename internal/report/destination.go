package report

import (
	"path/filepath"
	"regexp"
	"strings"
)

// No WSL, /mnt/<letra>/ é um drive do Windows (DrvFs): as permissões Unix 0700 e
// 0600 que o pacote usa não valem ali, e a pasta pode estar sincronizada com a
// nuvem (OneDrive).
var windowsDrive = regexp.MustCompile(`^/mnt/[a-zA-Z](/|$)`)

// DestinationWarning devolve um aviso quando o pacote vai ser gravado num drive do
// Windows a partir do WSL, ou "" se não houver o que avisar. versaoKernel é o
// conteúdo de /proc/version (vazio fora do Linux).
func DestinationWarning(dir, kernelVersion string) string {
	if !strings.Contains(strings.ToLower(kernelVersion), "microsoft") {
		return ""
	}
	abs, err := filepath.Abs(dir)
	if err != nil || !windowsDrive.MatchString(abs) {
		return ""
	}
	return "aviso: " + abs + " fica num drive do Windows; ali as permissões 0700/0600 do pacote não valem e a pasta pode ser sincronizada (OneDrive). Prefira --output-dir ~/triagem-out"
}
