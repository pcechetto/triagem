package server

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/report"
)

// packageName is the format of report.DirName. Only directories with this name
// are listed, served or removed: anything else in the folder is left alone.
var packageName = regexp.MustCompile(`^(\d{8}T\d{6}Z)_(pod|deploy|node)_[A-Za-z0-9._-]+$`)

// store keeps the packages in one folder. Every access by name goes through
// os.Root, which does not leave the folder, not even through a symbolic link.
type store struct {
	dir    string
	root   *os.Root
	loc    *time.Location
	keep   int
	maxAge time.Duration
	now    func() time.Time
}

func openStore(dir string, loc *time.Location, keep int, maxAge time.Duration, now func() time.Time) (*store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	s := &store{dir: dir, root: root, loc: loc, keep: keep, maxAge: maxAge, now: now}
	// Half-written packages of a process that was killed.
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), report.TempPrefix) {
			if err := root.RemoveAll(e.Name()); err != nil {
				return nil, err
			}
		}
	}
	return s, nil
}

func (s *store) write(p *evidence.Package) (string, error) {
	dir, err := report.Write(s.dir, p, s.loc)
	if err != nil {
		return "", err
	}
	return path.Base(strings.ReplaceAll(dir, string(os.PathSeparator), "/")), nil
}

// names returns the packages, newest first (the name starts with the UTC time).
func (s *store) names() ([]string, error) {
	entries, err := fs.ReadDir(s.root.FS(), ".")
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() && packageName.MatchString(e.Name()) {
			out = append(out, e.Name())
		}
	}
	slices.Sort(out)
	slices.Reverse(out)
	return out, nil
}

// prune removes what exceeds the count or the age, and returns what it removed.
func (s *store) prune() ([]string, error) {
	names, err := s.names()
	if err != nil {
		return nil, err
	}
	var removed []string
	for i, n := range names {
		at, err := time.Parse("20060102T150405Z", packageName.FindStringSubmatch(n)[1])
		if i < s.keep && (err != nil || s.now().Sub(at) <= s.maxAge) {
			continue
		}
		if err := s.root.RemoveAll(n); err != nil {
			return removed, err
		}
		removed = append(removed, n)
	}
	return removed, nil
}

// entry is one item of GET /v1/packages.
type entry struct {
	Name        string    `json:"name"`
	Kind        string    `json:"kind"`
	Target      string    `json:"target"`
	CollectedAt time.Time `json:"collectedAt"`
	Alert       string    `json:"alert,omitempty"`
	Source      string    `json:"source,omitempty"`
	Findings    []string  `json:"findings"` // codes of the hypotheses
}

func (s *store) list() ([]entry, error) {
	names, err := s.names()
	if err != nil {
		return nil, err
	}
	out := []entry{}
	for _, n := range names {
		b, err := s.root.ReadFile(path.Join(n, evidence.EvidenceFile))
		if err != nil {
			continue // removed by prune meanwhile
		}
		var p evidence.Package
		if json.Unmarshal(b, &p) != nil {
			continue
		}
		e := entry{Name: n, Kind: p.Kind, Target: p.Target, CollectedAt: p.CollectedAt, Findings: []string{}}
		if p.Trigger != nil {
			e.Alert, e.Source = p.Trigger.Alert, p.Trigger.Source
		}
		for _, f := range p.Findings {
			e.Findings = append(e.Findings, f.Code)
		}
		out = append(out, e)
	}
	return out, nil
}

// exists reports whether name is a package of this store.
func (s *store) exists(name string) bool {
	if !packageName.MatchString(name) {
		return false
	}
	st, err := s.root.Lstat(name)
	return err == nil && st.IsDir()
}

// archive writes the package as .tar.gz, with the package directory at the top.
func (s *store) archive(w io.Writer, name string) error {
	gz := gzip.NewWriter(w)
	tw := tar.NewWriter(gz)
	err := fs.WalkDir(s.root.FS(), name, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !d.IsDir() && !info.Mode().IsRegular() {
			return nil
		}
		h, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		h.Name = p
		h.Uid, h.Gid, h.Uname, h.Gname = 0, 0, "", ""
		if d.IsDir() {
			h.Name += "/"
			return tw.WriteHeader(h)
		}
		if err := tw.WriteHeader(h); err != nil {
			return err
		}
		f, err := s.root.Open(p)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(tw, f)
		return err
	})
	if err != nil {
		return err
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return gz.Close()
}
