package report

import (
	"encoding/json"

	"github.com/pcechetto/triagem/internal/evidence"
)

// JSON serializes the package. Times in RFC3339 UTC (time.Time default). The gaps of the pods
// of a Deployment go too, in podGaps: whoever reads only this file must know that a log is
// missing. They are joined here, as the end of the collection may still change their texts.
func JSON(p *evidence.Package) ([]byte, error) {
	b, err := json.MarshalIndent(struct {
		*evidence.Package
		PodGaps []evidence.PodGap `json:"podGaps,omitempty"`
	}{p, p.PodGaps()}, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}
