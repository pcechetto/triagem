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

	"github.com/pcechetto/triagem/internal/evidencia"
)

var inseguro = regexp.MustCompile(`[^A-Za-z0-9._-]`)

// NomeDiretorio: <UTC>_<tipo>_<alvo>, ex.: 20261214T153000Z_pod_ns_nome.
// UTC no nome para ordenar sem ambiguidade de fuso.
func NomeDiretorio(p *evidencia.Pacote) string {
	alvo := inseguro.ReplaceAllString(strings.ReplaceAll(p.Alvo, "/", "_"), "-")
	return p.ColetadoEm.UTC().Format("20060102T150405Z") + "_" + p.Tipo + "_" + alvo
}

// Escrever grava o pacote em base/<NomeDiretorio>.
func Escrever(base string, p *evidencia.Pacote, loc *time.Location) (string, error) {
	if err := os.MkdirAll(base, 0o755); err != nil {
		return "", err
	}
	final := filepath.Join(base, NomeDiretorio(p))
	return final, EscreverEm(final, p, loc)
}

// EscreverEm grava o pacote exatamente em final (que não pode existir). Escreve
// primeiro num diretório temporário ao lado e renomeia no fim, para nunca deixar
// um pacote pela metade. Permissões 0700/0600: logs podem conter dados sensíveis.
func EscreverEm(final string, p *evidencia.Pacote, loc *time.Location) (err error) {
	if _, err := os.Stat(final); err == nil {
		return fmt.Errorf("diretório já existe: %s", final)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(final), ".parcial-")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(tmp)
		}
	}()
	if err := gravar(tmp, p, loc); err != nil {
		return err
	}
	return os.Rename(tmp, final)
}

func gravar(dir string, p *evidencia.Pacote, loc *time.Location) error {
	for _, a := range p.Arquivos {
		if err := gravarArquivo(dir, filepath.Join("bruto", filepath.FromSlash(a.Nome)), a.Conteudo); err != nil {
			return err
		}
	}
	js, err := JSON(p)
	if err != nil {
		return err
	}
	if err := gravarArquivo(dir, "evidencias.json", js); err != nil {
		return err
	}
	if err := gravarArquivo(dir, "resumo.md", Markdown(p, loc)); err != nil {
		return err
	}
	for _, sp := range p.Subpacotes {
		sub, err := dentro(dir, filepath.FromSlash(sp.Dir))
		if err != nil {
			return err
		}
		if err := os.MkdirAll(sub, 0o700); err != nil {
			return err
		}
		if err := gravar(sub, sp.Pacote, loc); err != nil {
			return err
		}
	}
	return nil
}

func gravarArquivo(dir, rel string, conteudo []byte) error {
	caminho, err := dentro(dir, rel)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(caminho), 0o700); err != nil {
		return err
	}
	return os.WriteFile(caminho, conteudo, 0o600)
}

// dentro impede que um nome vindo do cluster escape do diretório do pacote.
func dentro(dir, rel string) (string, error) {
	caminho := filepath.Join(dir, rel)
	if !strings.HasPrefix(caminho, dir+string(os.PathSeparator)) {
		return "", fmt.Errorf("caminho inválido no pacote: %q", rel)
	}
	return caminho, nil
}
