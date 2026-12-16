// Package report grava o pacote de evidências em disco.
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

// DirName: <UTC>_<tipo>_<alvo>, ex.: 20261214T153000Z_pod_ns_nome.
// UTC no nome para ordenar sem ambiguidade de fuso.
func DirName(p *evidence.Package) string {
	target := unsafeChars.ReplaceAllString(strings.ReplaceAll(p.Target, "/", "_"), "-")
	return p.CollectedAt.UTC().Format("20060102T150405Z") + "_" + p.Kind + "_" + target
}

// maxCollisions limita a procura por um nome livre quando várias coletas do mesmo
// alvo caem no mesmo segundo (o nome tem precisão de segundo).
const maxCollisions = 100

// Write grava o pacote em base/<DirName>. Se esse diretório já
// existir (outra coleta do mesmo alvo no mesmo segundo), usa <nome>-2, <nome>-3
// e assim por diante, em vez de perder a coleta. Devolve o diretório usado.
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
		// O rename é atômico: se outra coleta criar o mesmo nome entre o Lstat e
		// aqui, o rename falha (destino não vazio) e tentamos o próximo.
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

// WriteAt grava o pacote exatamente em final (que não pode existir).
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

// prepareTemp grava o pacote num diretório temporário dentro de dir, para
// depois ser renomeado: nunca fica um pacote pela metade com o nome final.
// Permissões 0700/0600: logs podem conter dados sensíveis.
func prepareTemp(dir string, p *evidence.Package, loc *time.Location) (string, error) {
	tmp, err := os.MkdirTemp(dir, ".parcial-")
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
	for _, a := range p.Files {
		if err := writeFile(dir, filepath.Join(evidence.RawDir, filepath.FromSlash(a.Name)), a.Content); err != nil {
			return err
		}
	}
	js, err := JSON(p)
	if err != nil {
		return err
	}
	if err := writeFile(dir, evidence.EvidenceFile, js); err != nil {
		return err
	}
	if err := writeFile(dir, evidence.SummaryFile, Markdown(p, loc)); err != nil {
		return err
	}
	for _, sp := range p.Subpackages {
		sub, err := within(dir, filepath.FromSlash(sp.Dir))
		if err != nil {
			return err
		}
		if err := os.MkdirAll(sub, 0o700); err != nil {
			return err
		}
		if err := write(sub, sp.Package, loc); err != nil {
			return err
		}
	}
	return nil
}

func writeFile(dir, rel string, content []byte) error {
	path, err := within(dir, rel)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, content, 0o600)
}

// within impede que um nome vindo do cluster escape do diretório do pacote.
func within(dir, rel string) (string, error) {
	path := filepath.Join(dir, rel)
	if !strings.HasPrefix(path, dir+string(os.PathSeparator)) {
		return "", fmt.Errorf("invalid path in package: %q", rel)
	}
	return path, nil
}
