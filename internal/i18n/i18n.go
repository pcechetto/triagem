// Package i18n translates the human-facing text: help, messages, summary.md and
// the text fields of evidence.json. Gettext style: the English phrase is the
// key, and each catalog returns the translation. English is the default.
//
// The machine contract (JSON keys, codes, file names and markers such as
// [MASKED]) is never translated.
package i18n

import (
	"fmt"
	"strings"
)

// Lang is a supported language, as a BCP 47 tag.
type Lang string

const (
	English    Lang = "en"
	Portuguese Lang = "pt-BR"
)

// Supported lists the languages accepted by --lang and TRIAGEM_LANG.
var Supported = []Lang{English, Portuguese}

var catalogs = map[Lang]map[string]string{
	Portuguese: ptBR,
}

// Printer translates into one language. The zero value prints English.
type Printer struct {
	lang Lang
}

// New returns a Printer for the language; empty or unknown becomes English.
func New(l Lang) Printer {
	if _, ok := catalogs[l]; !ok {
		l = English
	}
	return Printer{lang: l}
}

// Lang returns the Printer's language.
func (p Printer) Lang() Lang {
	if p.lang == "" {
		return English
	}
	return p.lang
}

// T translates a phrase without formatting. Use it with fmt.Errorf when the phrase has %w.
func (p Printer) T(s string) string {
	if t, ok := catalogs[p.lang][s]; ok {
		return t
	}
	return s
}

// Tf translates the format and applies fmt.Sprintf.
// It calls fmt.Sprintf with format itself on the untranslated path so that go vet
// recognizes Tf as a formatting function and checks the arguments.
func (p Printer) Tf(format string, args ...any) string {
	if t, ok := catalogs[p.lang][format]; ok {
		return fmt.Sprintf(t, args...)
	}
	return fmt.Sprintf(format, args...)
}

// N marks a phrase for translation without translating it, for tables and
// constants that are translated later with T. The catalog test looks for T, Tf and N.
func N(s string) string { return s }

// Parse accepts en, pt, pt-BR and locale variants such as pt_BR.UTF-8.
func Parse(s string) (Lang, error) {
	switch base(s) {
	case "en":
		return English, nil
	case "pt":
		return Portuguese, nil
	}
	return "", fmt.Errorf("unsupported language %q (use en or pt-BR)", s)
}

// fromLocale interprets LC_ALL, LC_MESSAGES or LANG: Portuguese becomes pt-BR and
// any other language, including C and POSIX, becomes English.
func fromLocale(s string) Lang {
	if base(s) == "pt" {
		return Portuguese
	}
	return English
}

// base reduces "pt_BR.UTF-8@euro", "pt-BR" or "PT" to the language ("pt").
func base(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if i := strings.IndexAny(s, ".@"); i >= 0 {
		s = s[:i]
	}
	if i := strings.IndexAny(s, "_-"); i >= 0 {
		s = s[:i]
	}
	return s
}

// Detect picks the language, in order: the value of --lang, TRIAGEM_LANG, the
// first variable set among LC_ALL, LC_MESSAGES and LANG (as in POSIX), the system
// UI language (Windows, which does not set LANG) and, finally, English.
func Detect(flag string, getenv func(string) string) (Lang, error) {
	if flag != "" {
		return Parse(flag)
	}
	if v := getenv("TRIAGEM_LANG"); v != "" {
		l, err := Parse(v)
		if err != nil {
			return "", fmt.Errorf("TRIAGEM_LANG: %w", err)
		}
		return l, nil
	}
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := getenv(k); v != "" {
			return fromLocale(v), nil
		}
	}
	if l, ok := systemLang(); ok {
		return l, nil
	}
	return English, nil
}
