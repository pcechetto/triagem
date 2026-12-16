//go:build !windows

package i18n

// systemLang: fora do Windows, o idioma vem só das variáveis de locale.
func systemLang() (Lang, bool) { return "", false }
