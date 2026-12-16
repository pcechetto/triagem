//go:build windows

package i18n

import "syscall"

// systemLang reads the Windows UI language (GetUserDefaultUILanguage):
// PowerShell and cmd have no LANG. The primary language of the LANGID is in the
// low 10 bits; 0x16 is Portuguese.
func systemLang() (Lang, bool) {
	proc := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage")
	if proc.Find() != nil {
		return "", false
	}
	id, _, _ := proc.Call()
	if id == 0 {
		return "", false
	}
	if id&0x3ff == 0x16 {
		return Portuguese, true
	}
	return English, true
}
