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

// maxColisoes limita a procura por um nome livre quando várias coletas do mesmo
// alvo caem no mesmo segundo (o nome tem precisão de segundo).
const maxColisoes = 100

// Escrever grava o pacote em base/<NomeDiretorio>. Se esse diretório já
// existir (outra coleta do mesmo alvo no mesmo segundo), usa <nome>-2, <nome>-3
// e assim por diante, em vez de perder a coleta. Devolve o diretório usado.
func Escrever(base string, p *evidencia.Pacote, loc *time.Location) (string, error) {
	if err := os.MkdirAll(base, 0o755); err != nil {
		return "", err
	}
	nome := NomeDiretorio(p)
	tmp, err := prepararTemporario(base, p, loc)
	if err != nil {
		return "", err
	}
	for i := 1; i <= maxColisoes; i++ {
		final := filepath.Join(base, nome)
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
	return "", fmt.Errorf("já existem %d pacotes %s* em %s; use outro --output-dir", maxColisoes, nome, base)
}

// EscreverEm grava o pacote exatamente em final (que não pode existir).
func EscreverEm(final string, p *evidencia.Pacote, loc *time.Location) error {
	if _, err := os.Stat(final); err == nil {
		return fmt.Errorf("diretório já existe: %s", final)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	tmp, err := prepararTemporario(filepath.Dir(final), p, loc)
	if err != nil {
		return err
	}
	if err := os.Rename(tmp, final); err != nil {
		os.RemoveAll(tmp)
		return err
	}
	return nil
}

// prepararTemporario grava o pacote num diretório temporário dentro de dir, para
// depois ser renomeado: nunca fica um pacote pela metade com o nome final.
// Permissões 0700/0600: logs podem conter dados sensíveis.
func prepararTemporario(dir string, p *evidencia.Pacote, loc *time.Location) (string, error) {
	tmp, err := os.MkdirTemp(dir, ".parcial-")
	if err != nil {
		return "", err
	}
	if err := gravar(tmp, p, loc); err != nil {
		os.RemoveAll(tmp)
		return "", err
	}
	return tmp, nil
}

func gravar(dir string, p *evidencia.Pacote, loc *time.Location) error {
	for _, a := range p.Arquivos {
		if err := gravarArquivo(dir, filepath.Join(evidencia.DirBruto, filepath.FromSlash(a.Nome)), a.Conteudo); err != nil {
			return err
		}
	}
	js, err := JSON(p)
	if err != nil {
		return err
	}
	if err := gravarArquivo(dir, evidencia.ArquivoEvidencias, js); err != nil {
		return err
	}
	if err := gravarArquivo(dir, evidencia.ArquivoResumo, Markdown(p, loc)); err != nil {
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
