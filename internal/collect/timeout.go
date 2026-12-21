package collect

import (
	"context"
	"errors"
	"regexp"

	"github.com/pcechetto/triagem/internal/evidence"
)

// deadlineText is how a call cut by the deadline fails: the context error or,
// when client-go's rate limiter sees that the wait would pass the deadline,
// its own message.
var deadlineText = regexp.MustCompile(`context deadline exceeded|rate: Wait\(n=\d+\) would exceed context deadline`)

// MarkTimeout says, in the gaps, that the collection deadline cut them. A
// call cut by the deadline fails with "context deadline exceeded", which does
// not tell that --timeout ended it. When ctx ended by its deadline, that text
// in the gaps of p and of its subpackages names the timeout instead. It
// returns how many gaps changed. A deadline the API server reports in its own
// message is left alone, as ctx did not end.
func (c *Collector) MarkTimeout(ctx context.Context, p *evidence.Package) int {
	if p == nil || c.Timeout <= 0 || !errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return 0
	}
	return markTimeout(p, c.Msg.Tf("--timeout of %s reached", c.Timeout))
}

func markTimeout(p *evidence.Package, with string) int {
	n := 0
	for i := range p.Gaps {
		if deadlineText.MatchString(p.Gaps[i].Text) {
			p.Gaps[i].Text = deadlineText.ReplaceAllLiteralString(p.Gaps[i].Text, with)
			n++
		}
	}
	for _, sp := range p.Subpackages {
		n += markTimeout(sp.Package, with)
	}
	return n
}
