package report

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/pcechetto/triagem/internal/i18n"
)

// No WSL, /mnt/<letra>/ é um drive do Windows (DrvFs): as permissões Unix 0700 e
// 0600 que o pacote usa não valem ali, e a pasta pode estar sincronizada com a
// nuvem (OneDrive).
var windowsDrive = regexp.MustCompile(`^/mnt/[a-zA-Z](/|$)`)

// DestinationWarning devolve um aviso quando o pacote vai ser gravado num drive do
// Windows a partir do WSL, ou "" se não houver o que avisar. kernelVersion é o
// conteúdo de /proc/version (vazio fora do Linux).
func DestinationWarning(dir, kernelVersion string, msg i18n.Printer) string {
	if !strings.Contains(strings.ToLower(kernelVersion), "microsoft") {
		return ""
	}
	abs, err := filepath.Abs(dir)
	if err != nil || !windowsDrive.MatchString(abs) {
		return ""
	}
	return msg.Tf("warning: %s is on a Windows drive; the package's 0700/0600 permissions do not apply there and the folder may be synced (OneDrive). Prefer --output-dir ~/triagem-out", abs)
}
