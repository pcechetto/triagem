package i18n

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// messages returns the phrases passed as literals to T, Tf and N across the
// module's code (excluding tests), with the position of each.
func messages(t *testing.T) map[string]string {
	t.Helper()
	root := filepath.Join("..", "..")
	found := map[string]string{}
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "testdata") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || (sel.Sel.Name != "T" && sel.Sel.Name != "Tf" && sel.Sel.Name != "N") {
				return true
			}
			lit, ok := call.Args[0].(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				// T with a variable: the phrase must have been marked with N at its origin.
				return true
			}
			s, err := strconv.Unquote(lit.Value)
			if err != nil {
				t.Fatalf("%s: %v", fset.Position(lit.Pos()), err)
			}
			found[s] = fset.Position(lit.Pos()).String()
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

var verbRe = regexp.MustCompile(`%(\[\d+\])?[-+# 0]*\d*(\.\d+)?[a-zA-Z%]`)

// verbs returns the format verbs, without explicit indexes and in order, to
// compare original and translation (the translation may reorder with %[n]).
func verbs(s string) []string {
	var v []string
	for _, m := range verbRe.FindAllString(s, -1) {
		v = append(v, regexp.MustCompile(`\[\d+\]`).ReplaceAllString(m, ""))
	}
	sort.Strings(v)
	return v
}

// Every phrase in the code has a translation in each catalog, with the same
// format verbs, and no catalog keeps a translation the code no longer uses.
func TestCatalogs(t *testing.T) {
	msgs := messages(t)
	if len(msgs) < 50 {
		t.Fatalf("only %d phrases found; is the test scanning the right place?", len(msgs))
	}
	for lang, cat := range catalogs {
		for s, pos := range msgs {
			tr, ok := cat[s]
			if !ok {
				t.Errorf("%s: no %s translation for %q", pos, lang, s)
				continue
			}
			if strings.Join(verbs(s), " ") != strings.Join(verbs(tr), " ") {
				t.Errorf("%s: different format verbs in %s:\n  %q\n  %q", pos, lang, s, tr)
			}
		}
		for s := range cat {
			if _, ok := msgs[s]; !ok {
				t.Errorf("%s translation unused in the code: %q", lang, s)
			}
		}
	}
}

func TestDetect(t *testing.T) {
	env := func(kv ...string) func(string) string {
		m := map[string]string{}
		for i := 0; i+1 < len(kv); i += 2 {
			m[kv[i]] = kv[i+1]
		}
		return func(k string) string { return m[k] }
	}
	cases := []struct {
		name, flag string
		getenv     func(string) string
		want       Lang
		wantErr    bool
	}{
		{"flag beats the environment", "pt-BR", env("LANG", "en_US.UTF-8"), Portuguese, false},
		{"flag en", "en", env("TRIAGEM_LANG", "pt-BR"), English, false},
		{"invalid flag", "es", env(), "", true},
		{"TRIAGEM_LANG beats LANG", "", env("TRIAGEM_LANG", "pt", "LANG", "en_US.UTF-8"), Portuguese, false},
		{"invalid TRIAGEM_LANG", "", env("TRIAGEM_LANG", "fr"), "", true},
		{"LC_ALL beats LANG", "", env("LC_ALL", "C", "LANG", "pt_BR.UTF-8"), English, false},
		{"LC_MESSAGES", "", env("LC_MESSAGES", "pt_BR.UTF-8", "LANG", "en_US.UTF-8"), Portuguese, false},
		{"LANG pt_BR", "", env("LANG", "pt_BR.UTF-8"), Portuguese, false},
		{"LANG pt_PT", "", env("LANG", "pt_PT.UTF-8"), Portuguese, false},
		{"LANG of another language", "", env("LANG", "es_ES.UTF-8"), English, false},
		{"LANG C.UTF-8 (WSL)", "", env("LANG", "C.UTF-8"), English, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Detect(c.flag, c.getenv)
			if (err != nil) != c.wantErr || got != c.want {
				t.Errorf("Detect(%q) = %q, %v; want %q, wantErr=%v", c.flag, got, err, c.want, c.wantErr)
			}
		})
	}
}

func TestPrinter(t *testing.T) {
	var zero Printer
	if zero.Lang() != English || zero.Tf("%d pods", 2) != "2 pods" {
		t.Error("zero Printer should print English")
	}
	if New("xx").Lang() != English {
		t.Error("unknown language should become English")
	}
	if New(Portuguese).T("phrase without translation") != "phrase without translation" {
		t.Error("phrase without translation should come out as is")
	}
}
