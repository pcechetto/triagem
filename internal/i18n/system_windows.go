//go:build windows

package i18n

import "syscall"

// systemLang lê o idioma da interface do Windows (GetUserDefaultUILanguage):
// no PowerShell e no cmd não há LANG. O idioma primário do LANGID está nos 10
// bits baixos; 0x16 é português.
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
