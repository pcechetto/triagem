// Package i18n traduz o texto voltado a pessoas: help, mensagens, summary.md e
// os campos de texto do evidence.json. Estilo gettext: a frase em inglês é a
// chave, e cada catálogo devolve a tradução. Inglês é o padrão.
//
// O contrato da máquina (chaves do JSON, códigos, nomes de arquivo e
// marcadores como [MASKED]) nunca é traduzido.
package i18n

import (
	"fmt"
	"strings"
)

// Lang é um idioma suportado, como tag BCP 47.
type Lang string

const (
	English    Lang = "en"
	Portuguese Lang = "pt-BR"
)

// Supported lista os idiomas aceitos por --lang e TRIAGEM_LANG.
var Supported = []Lang{English, Portuguese}

var catalogs = map[Lang]map[string]string{
	Portuguese: ptBR,
}

// Printer traduz para um idioma. O valor zero imprime em inglês.
type Printer struct {
	lang Lang
}

// New devolve um Printer para o idioma; vazio ou desconhecido vira inglês.
func New(l Lang) Printer {
	if _, ok := catalogs[l]; !ok {
		l = English
	}
	return Printer{lang: l}
}

// Lang devolve o idioma do Printer.
func (p Printer) Lang() Lang {
	if p.lang == "" {
		return English
	}
	return p.lang
}

// T traduz uma frase sem formatar. Use com fmt.Errorf quando a frase tem %w.
func (p Printer) T(s string) string {
	if t, ok := catalogs[p.lang][s]; ok {
		return t
	}
	return s
}

// Tf traduz o formato e aplica fmt.Sprintf.
// Chama fmt.Sprintf com o próprio format no caminho sem tradução para o go vet
// reconhecer Tf como função de formatação e conferir os argumentos.
func (p Printer) Tf(format string, args ...any) string {
	if t, ok := catalogs[p.lang][format]; ok {
		return fmt.Sprintf(t, args...)
	}
	return fmt.Sprintf(format, args...)
}

// N marca uma frase para tradução sem traduzi-la, para tabelas e constantes que
// são traduzidas depois com T. O teste do catálogo procura T, Tf e N.
func N(s string) string { return s }

// Parse aceita en, pt, pt-BR e variantes de locale como pt_BR.UTF-8.
func Parse(s string) (Lang, error) {
	switch base(s) {
	case "en":
		return English, nil
	case "pt":
		return Portuguese, nil
	}
	return "", fmt.Errorf("unsupported language %q (use en or pt-BR)", s)
}

// fromLocale interpreta LC_ALL, LC_MESSAGES ou LANG: português vira pt-BR e
// qualquer outro idioma, inclusive C e POSIX, vira inglês.
func fromLocale(s string) Lang {
	if base(s) == "pt" {
		return Portuguese
	}
	return English
}

// base reduz "pt_BR.UTF-8@euro", "pt-BR" ou "PT" ao idioma ("pt").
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

// Detect escolhe o idioma, em ordem: o valor de --lang, TRIAGEM_LANG, a primeira
// variável definida entre LC_ALL, LC_MESSAGES e LANG (como no POSIX), o idioma
// da interface do sistema (Windows, que não define LANG) e, por fim, inglês.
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
