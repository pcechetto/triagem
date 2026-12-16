//go:build !windows

package i18n

// systemLang: outside Windows, the language comes only from the locale variables.
func systemLang() (Lang, bool) { return "", false }
