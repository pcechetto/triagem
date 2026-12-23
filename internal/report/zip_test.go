package report

import (
	"archive/zip"
	"bytes"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

// The .zip has the same files as the folder, byte by byte, subpackages included.
func TestZipSameAsWrite(t *testing.T) {
	for name, p := range map[string]*evidence.Package{"pod": oomPackage(i18n.Printer{}), "deploy": deployPackage(i18n.Printer{})} {
		t.Run(name, func(t *testing.T) {
			base := t.TempDir()
			dir, err := Write(base, p, saoPaulo(t))
			if err != nil {
				t.Fatal(err)
			}
			b, err := Zip(p, saoPaulo(t))
			if err != nil {
				t.Fatal(err)
			}
			zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
			if err != nil {
				t.Fatal(err)
			}
			inZip := map[string]string{}
			for _, f := range zr.File {
				if f.Mode().Perm() != 0o600 {
					t.Errorf("%s: mode %v", f.Name, f.Mode())
				}
				if !f.Modified.Equal(p.CollectedAt) {
					t.Errorf("%s: time %v, want %v", f.Name, f.Modified, p.CollectedAt)
				}
				r, err := f.Open()
				if err != nil {
					t.Fatal(err)
				}
				c, err := io.ReadAll(r)
				if err != nil {
					t.Fatal(err)
				}
				inZip[f.Name] = string(c)
			}
			n := 0
			err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return err
				}
				n++
				rel, _ := filepath.Rel(base, path)
				want, err := os.ReadFile(path)
				if got, ok := inZip[filepath.ToSlash(rel)]; !ok || got != string(want) {
					t.Errorf("%s: missing or different in the zip", rel)
				}
				return err
			})
			if err != nil {
				t.Fatal(err)
			}
			if n == 0 || n != len(inZip) {
				t.Errorf("%d files in the folder, %d in the zip", n, len(inZip))
			}
		})
	}
}

// A name that comes from the cluster does not leave the folder when the .zip is extracted.
func TestZipRefusesPathOutside(t *testing.T) {
	p := deployPackage(i18n.Printer{})
	p.Subpackages[0].Dir = "../out"
	if _, err := Zip(p, saoPaulo(t)); err == nil {
		t.Error("subpackage outside the folder was accepted")
	}
	p = deployPackage(i18n.Printer{})
	p.Subpackages[0].Package.AddFile("../../summary.md", []byte("x")) // inside the package, outside the subpackage
	if _, err := Zip(p, saoPaulo(t)); err == nil {
		t.Error("file outside the subpackage was accepted")
	}
}
