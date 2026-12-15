package collect

import "regexp"

const Mascarado = "[MASCARADO]"

// Padrões de credencial mascarados em logs (arquivo bruto, trecho e erros).
// O pacote pode ir para uma IA ou para outro time: credencial nunca é necessária
// para a análise. Dados pessoais estão fora do escopo (logs sem PII, decisão de 2026-12).
var padroesCredencial = []struct {
	re   *regexp.Regexp
	troc string
}{
	// Bloco de chave privada inteiro.
	{regexp.MustCompile(`(?s)-----BEGIN [A-Z ]*PRIVATE KEY-----.*?-----END [A-Z ]*PRIVATE KEY-----`), "[MASCARADO: chave privada]"},
	// JWT (header.payload.assinatura em base64url).
	{regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{5,}\.[A-Za-z0-9_-]{5,}\.[A-Za-z0-9_-]{5,}`), "[MASCARADO: jwt]"},
	// Authorization: Bearer/Basic <valor>.
	{regexp.MustCompile(`(?i)\b(bearer|basic)\s+[A-Za-z0-9._~+/=-]{8,}`), "$1 " + Mascarado},
	// Usuário e senha embutidos em URL: esquema://usuario:senha@host.
	{regexp.MustCompile(`(?i)\b([a-z][a-z0-9+.-]*://[^/\s:@]+):[^@\s/]+@`), "$1:" + Mascarado + "@"},
	// Chave de acesso AWS.
	{regexp.MustCompile(`\b(AKIA|ASIA)[0-9A-Z]{16}\b`), "[MASCARADO: chave aws]"},
	// chave=valor, chave: valor e "chave": "valor" para nomes que indicam segredo.
	{regexp.MustCompile(`(?i)\b([\w.-]*(?:password|passwd|senha|secret|token|api[_-]?key|access[_-]?key|private[_-]?key)[\w.-]*)("?\s*[=:]\s*"?)([^\s"',;&}]+)`), "$1$2" + Mascarado},
}

// MascararCredenciais substitui credenciais conhecidas por marcadores.
func MascararCredenciais(b []byte) []byte {
	for _, p := range padroesCredencial {
		b = p.re.ReplaceAll(b, []byte(p.troc))
	}
	return b
}

var chaveAnotacaoSensivel = regexp.MustCompile(`(?i)(password|passwd|senha|secret|token|api[_-]?key|credential)`)
