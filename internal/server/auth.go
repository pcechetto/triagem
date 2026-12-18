package server

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
)

// minToken is enough for "openssl rand -hex 16"; the docs recommend -hex 32.
const minToken = 32

// tokens reads the two Bearer tokens from files. They have different powers: the
// alert token, which lives in the monitoring tool, only starts collections; the
// read token downloads the packages, which have logs. The files are read again on
// each request, so replacing the Secret needs no restart.
type tokens struct{ alertFile, readFile string }

func (t tokens) load() (alert, read string, err error) {
	if alert, err = readToken("alert", t.alertFile); err != nil {
		return "", "", err
	}
	if read, err = readToken("read", t.readFile); err != nil {
		return "", "", err
	}
	if alert == read {
		return "", "", errors.New("the alert token and the read token must be different")
	}
	return alert, read, nil
}

func readToken(name, file string) (string, error) {
	if file == "" {
		return "", fmt.Errorf("%s token: no file given", name)
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return "", fmt.Errorf("%s token: %w", name, err)
	}
	v := strings.TrimSpace(string(b))
	if len(v) < minToken {
		return "", fmt.Errorf("%s token in %s is too short: use at least %d characters, e.g. openssl rand -hex 32", name, file, minToken)
	}
	return v, nil
}

// bearer reports whether the request carries the token. It compares hashes in
// constant time, so the response time tells nothing about the content or the length.
func bearer(r *http.Request, token string) bool {
	scheme, got, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return false
	}
	a, b := sha256.Sum256([]byte(strings.TrimSpace(got))), sha256.Sum256([]byte(token))
	return subtle.ConstantTimeCompare(a[:], b[:]) == 1
}
