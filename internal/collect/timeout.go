package collect

import (
	"context"
	"errors"
	"net"
	"net/http"
	"regexp"

	apierrors "k8s.io/apimachinery/pkg/api/errors"

	"github.com/pcechetto/triagem/internal/evidence"
)

// deadlineText is how a call cut by the deadline fails: the context error or,
// when client-go's rate limiter sees that the wait would pass the deadline,
// its own message, some time before the deadline.
var (
	limiterText  = regexp.MustCompile(`rate: Wait\(n=\d+\) would exceed context deadline`)
	deadlineText = regexp.MustCompile(`context deadline exceeded|` + limiterText.String())
)

// Temporary tells whether a read may work later: the API server did not answer in time,
// or answered that it cannot serve now. A target that does not exist or a denied
// access gives the same error again.
func Temporary(err error) bool {
	if err == nil {
		return false
	}
	if st := apierrors.APIStatus(nil); errors.As(err, &st) {
		code := st.Status().Code
		return code == http.StatusTooManyRequests || code >= http.StatusInternalServerError
	}
	var ne net.Error // also the *url.Error of a refused or broken connection
	return errors.Is(err, context.DeadlineExceeded) || errors.As(err, &ne) || limiterText.MatchString(err.Error())
}

// MarkTimeout says, in the gaps, that the collection deadline cut them. A
// call cut by the deadline fails with "context deadline exceeded", which does
// not tell that --timeout ended it. When ctx ended by its deadline, that text
// in the gaps of p and of its subpackages names the timeout instead. It
// returns how many gaps changed. A deadline the API server reports in its own
// message is left alone, as ctx did not end; the one of the rate limiter is always
// the one of ctx.
func (c *Collector) MarkTimeout(ctx context.Context, p *evidence.Package) int {
	if p == nil || c.Timeout <= 0 {
		return 0
	}
	text := limiterText
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		text = deadlineText
	}
	return markTimeout(p, text, c.Msg.Tf("--timeout of %s reached", c.Timeout))
}

func markTimeout(p *evidence.Package, text *regexp.Regexp, with string) int {
	n := 0
	for i := range p.Gaps {
		if text.MatchString(p.Gaps[i].Text) {
			p.Gaps[i].Text = text.ReplaceAllLiteralString(p.Gaps[i].Text, with)
			n++
		}
	}
	for _, sp := range p.Subpackages {
		n += markTimeout(sp.Package, text, with)
	}
	return n
}
