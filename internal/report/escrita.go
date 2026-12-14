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

// Escrever grava o pacote em base/<NomeDiretorio>. Escreve primeiro num diretório
// temporário e renomeia no fim, para nunca deixar um pacote pela metade.
// Permissões 0700/0600: logs podem conter dados sensíveis.
func Escrever(base string, p *evidencia.Pacote, loc *time.Location) (dir string, err error) {
	if err := os.MkdirAll(base, 0o755); err != nil {
		return "", err
	}
	final := filepath.Join(base, NomeDiretorio(p))
	if _, err := os.Stat(final); err == nil {
		return "", fmt.Errorf("diretório já existe: %s", final)
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}

	tmp, err := os.MkdirTemp(base, ".parcial-")
	if err != nil {
		return "", err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(tmp)
		}
	}()

	for _, a := range p.Arquivos {
		caminho := filepath.Join(tmp, "bruto", filepath.FromSlash(a.Nome))
		if !strings.HasPrefix(caminho, filepath.Join(tmp, "bruto")+string(os.PathSeparator)) {
			return "", fmt.Errorf("nome de arquivo inválido: %q", a.Nome)
		}
		if err := os.MkdirAll(filepath.Dir(caminho), 0o700); err != nil {
			return "", err
		}
		if err := os.WriteFile(caminho, a.Conteudo, 0o600); err != nil {
			return "", err
		}
	}

	js, err := JSON(p)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(tmp, "evidencias.json"), js, 0o600); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(tmp, "resumo.md"), Markdown(p, loc), 0o600); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, final); err != nil {
		return "", err
	}
	return final, nil
}
