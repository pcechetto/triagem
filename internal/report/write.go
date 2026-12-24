// Package report writes the evidence package to disk.
package report

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

var unsafeChars = regexp.MustCompile(`[^A-Za-z0-9._-]`)

// maxDirName leaves room, in the 255 bytes of a file name, for the suffix of Write (-100)
// and for the .tar.gz of a download.
const maxDirName = 255 - len("-100") - len(".tar.gz")

// DirName: <UTC>_<kind>_<target>, e.g. 20261214T153000Z_pod_ns_name.
// The middle of a target too long for a file name is left out.
// UTC in the name so it sorts without timezone ambiguity.
func DirName(p *evidence.Package) string {
	target := unsafeChars.ReplaceAllString(strings.ReplaceAll(p.Target, "/", "_"), "-")
	prefix := p.CollectedAt.UTC().Format("20060102T150405Z") + "_" + p.Kind + "_"
	// The namespace and the end, which tells one pod from another, stay.
	const cut = "..."
	if room := maxDirName - len(prefix); len(target) > room {
		head := (room - len(cut)) / 2
		target = target[:head] + cut + target[len(target)-(room-len(cut)-head):]
	}
	return prefix + target
}

// maxCollisions caps the search for a free name when several collections of the
// same target fall in the same second (the name has one-second precision).
const maxCollisions = 100

// Write writes the package to base/<DirName>. If that directory already exists
// (another collection of the same target in the same second), it uses <name>-2,
// <name>-3 and so on, instead of losing the collection. It returns the directory used.
func Write(base string, p *evidence.Package, loc *time.Location) (string, error) {
	if err := os.MkdirAll(base, 0o755); err != nil {
		return "", err
	}
	name := DirName(p)
	tmp, err := prepareTemp(base, p, loc)
	if err != nil {
		return "", err
	}
	for i := 1; i <= maxCollisions; i++ {
		final := filepath.Join(base, name)
		if i > 1 {
			final = fmt.Sprintf("%s-%d", final, i)
		}
		if _, err := os.Lstat(final); err == nil {
			continue
		}
		// The rename is atomic: if another collection creates the same name between the
		// Lstat and here, the rename fails (destination not empty) and we try the next one.
		err := os.Rename(tmp, final)
		if err == nil {
			return final, nil
		}
		if _, errStat := os.Lstat(final); errStat == nil {
			continue
		}
		os.RemoveAll(tmp)
		return "", err
	}
	os.RemoveAll(tmp)
	return "", errors.New(i18n.New(i18n.Lang(p.Language)).Tf("%d packages %s* already exist in %s; use another --output-dir", maxCollisions, name, base))
}

// WriteAt writes the package exactly at final (which must not exist).
func WriteAt(final string, p *evidence.Package, loc *time.Location) error {
	if _, err := os.Stat(final); err == nil {
		return errors.New(i18n.New(i18n.Lang(p.Language)).Tf("directory already exists: %s", final))
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	tmp, err := prepareTemp(filepath.Dir(final), p, loc)
	if err != nil {
		return err
	}
	if err := os.Rename(tmp, final); err != nil {
		os.RemoveAll(tmp)
		return err
	}
	return nil
}

// TempPrefix starts the name of the directory of a package still being written.
const TempPrefix = ".partial-"

// prepareTemp writes the package to a temporary directory inside dir, to be
// renamed afterwards: a half-written package never carries the final name.
// Permissions 0700/0600: logs may contain sensitive data.
func prepareTemp(dir string, p *evidence.Package, loc *time.Location) (string, error) {
	tmp, err := os.MkdirTemp(dir, TempPrefix)
	if err != nil {
		return "", err
	}
	if err := write(tmp, p, loc); err != nil {
		os.RemoveAll(tmp)
		return "", err
	}
	return tmp, nil
}

func write(dir string, p *evidence.Package, loc *time.Location) error {
	return each(dir, p, loc, func(path string, content []byte) error {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return err
		}
		return os.WriteFile(path, content, 0o600)
	})
}

// each calls add for every file of the package, with its path inside dir. The folder and
// the .zip (Zip) both come from here, so they have the same files.
func each(dir string, p *evidence.Package, loc *time.Location, add func(path string, content []byte) error) error {
	file := func(rel string, content []byte) error {
		path, err := within(dir, rel)
		if err != nil {
			return err
		}
		return add(path, content)
	}
	for _, a := range p.Files {
		if err := file(filepath.Join(evidence.RawDir, filepath.FromSlash(a.Name)), a.Content); err != nil {
			return err
		}
	}
	js, err := JSON(p)
	if err != nil {
		return err
	}
	if err := file(evidence.EvidenceFile, js); err != nil {
		return err
	}
	if err := file(evidence.SummaryFile, Markdown(p, loc)); err != nil {
		return err
	}
	for _, sp := range p.Subpackages {
		sub, err := within(dir, filepath.FromSlash(sp.Dir))
		if err != nil {
			return err
		}
		if err := each(sub, sp.Package, loc, add); err != nil {
			return err
		}
	}
	return nil
}

// within prevents a name coming from the cluster from escaping the package directory.
// dir is cleaned first, as Join cleans path: os.MkdirTemp keeps a base like
// ./triagem-out (the default --output-dir) as given.
func within(dir, rel string) (string, error) {
	dir = filepath.Clean(dir)
	path := filepath.Join(dir, rel)
	if !strings.HasPrefix(path, dir+string(os.PathSeparator)) {
		return "", fmt.Errorf("invalid path in package: %q", rel)
	}
	return path, nil
}
