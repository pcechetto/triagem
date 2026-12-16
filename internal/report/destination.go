package report

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/pcechetto/triagem/internal/i18n"
)

// On WSL, /mnt/<letter>/ is a Windows drive (DrvFs): the Unix 0700 and 0600
// permissions the package uses do not apply there, and the folder may be synced
// to the cloud (OneDrive).
var windowsDrive = regexp.MustCompile(`^/mnt/[a-zA-Z](/|$)`)

// DestinationWarning returns a warning when the package is about to be written
// to a Windows drive from WSL, or "" if there is nothing to warn about.
// kernelVersion is the content of /proc/version (empty outside Linux).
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
