package report

import (
	"encoding/json"

	"github.com/pcechetto/triagem/internal/evidence"
)

// JSON serializa o pacote. Horários em RFC3339 UTC (padrão de time.Time).
func JSON(p *evidence.Package) ([]byte, error) {
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}
