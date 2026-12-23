package report

import (
	"archive/zip"
	"bytes"
	"path/filepath"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
)

// Zip returns the package as a .zip, with the same files Write creates inside a
// folder named DirName. It does not touch the disk: the browser has none.
func Zip(p *evidence.Package, loc *time.Location) ([]byte, error) {
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	err := each(DirName(p), p, loc, func(path string, content []byte) error {
		h := &zip.FileHeader{Name: filepath.ToSlash(path), Method: zip.Deflate, Modified: p.CollectedAt.UTC()}
		h.SetMode(0o600) // logs may contain sensitive data
		f, err := zw.CreateHeader(h)
		if err != nil {
			return err
		}
		_, err = f.Write(content)
		return err
	})
	if err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
