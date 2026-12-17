package diagnose

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pcechetto/triagem/internal/evidence"
)

// Resolve reads, in the package written at dir, the value a citation points to,
// in the same form as Citation.Value (long texts truncated). A citation is valid
// when Resolve returns its Value: this is how tests, and anyone auditing a
// package, check that a hypothesis rests on data that is there.
func Resolve(dir string, c evidence.Citation) (string, error) {
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(c.File)))
	if err != nil {
		return "", err
	}
	if strings.HasSuffix(c.File, ".json") {
		var doc any
		if err := json.Unmarshal(data, &doc); err != nil {
			return "", err
		}
		v, err := walk(doc, c.Path)
		if err != nil {
			return "", fmt.Errorf("%s %s: %w", c.File, c.Path, err)
		}
		switch x := v.(type) {
		case string:
			return clip(x), nil
		case float64:
			return strconv.FormatFloat(x, 'f', -1, 64), nil
		case bool:
			return strconv.FormatBool(x), nil
		}
		return "", fmt.Errorf("%s %s: not a scalar value", c.File, c.Path)
	}
	n, err := strconv.Atoi(strings.TrimPrefix(c.Path, "L"))
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if !strings.HasPrefix(c.Path, "L") || err != nil || n < 1 || n > len(lines) {
		return "", fmt.Errorf("%s: invalid line %q", c.File, c.Path)
	}
	return clip(lines[n-1]), nil
}

// walk follows a JSON pointer (RFC 6901).
func walk(doc any, ptr string) (any, error) {
	if ptr == "" {
		return doc, nil
	}
	if !strings.HasPrefix(ptr, "/") {
		return nil, fmt.Errorf("pointer without a leading /")
	}
	for _, tok := range strings.Split(ptr[1:], "/") {
		tok = strings.ReplaceAll(strings.ReplaceAll(tok, "~1", "/"), "~0", "~")
		switch x := doc.(type) {
		case map[string]any:
			v, ok := x[tok]
			if !ok {
				return nil, fmt.Errorf("no key %q", tok)
			}
			doc = v
		case []any:
			i, err := strconv.Atoi(tok)
			if err != nil || i < 0 || i >= len(x) {
				return nil, fmt.Errorf("no index %q", tok)
			}
			doc = x[i]
		default:
			return nil, fmt.Errorf("cannot descend into %q", tok)
		}
	}
	return doc, nil
}
