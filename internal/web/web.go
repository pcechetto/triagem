// Package web runs a collection for a page in the browser: the Rancher extension. The
// requests go to the address of the cluster in Rancher with the session of the person,
// so each one reads only what they already can. The collection, the rules and the
// package are the ones of the CLI.
package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"

	"github.com/pcechetto/triagem/internal/collect"
	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
	"github.com/pcechetto/triagem/internal/kube"
	"github.com/pcechetto/triagem/internal/report"
)

// Defaults of the CLI flags --timeout and --max-pods.
const (
	timeout = time.Minute
	maxPods = 5
)

// Request is what the page sends.
type Request struct {
	Host      string `json:"host"`      // https://<rancher>/k8s/clusters/<id>
	Cluster   string `json:"cluster"`   // name of the cluster in Rancher, recorded as the context
	Target    string `json:"target"`    // as in triagem collect
	Namespace string `json:"namespace"` // optional
	Kind      string `json:"kind"`      // auto (default), pod, deploy or node
	Language  string `json:"language"`  // en or pt-BR; anything else is English
	Timezone  string `json:"timezone"`  // IANA name; empty or unknown is UTC
}

// Result is the package, in the three forms the page uses.
type Result struct {
	Name     string // folder of the package, and name of the .zip
	Evidence []byte // evidence.json
	Summary  []byte // summary.md
	Zip      []byte
	Observed []string // what the page shows first; `code` marks as in summary.md
	Gaps     []string // what could not be collected, as in summary.md
	// Hypotheses has the ones of summary.md, in JSON: one for the pods that share it.
	Hypotheses []byte
}

// Codes of Error, for the page to choose what to show.
const (
	CodeSession     = "session"     // the person has to log in again
	CodeAccess      = "access"      // Rancher or the cluster denied it
	CodeNotFound    = "notFound"    // no such target
	CodeAmbiguous   = "ambiguous"   // more than one target may have this name
	CodeUnreachable = "unreachable" // no answer from Rancher or from the cluster
	CodeOther       = "other"
)

// Error is a failure in words for someone who does not use a terminal.
type Error struct {
	Code string `json:"code"`
	Text string `json:"text"` // what to do; may be empty
	// Detail is the original error, for whoever helps the person.
	Detail string `json:"detail"`
}

func (e *Error) Error() string { return e.Detail }

// Collect collects the target. The error, if any, is an *Error.
func Collect(ctx context.Context, r Request, version string) (*Result, error) {
	msg := i18n.New(i18n.Lang(r.Language))
	loc, err := time.LoadLocation(r.Timezone)
	if err != nil {
		loc = time.UTC
	}
	cs, err := kube.ForHost(r.Host, msg)
	if err != nil {
		return nil, explain(err, r, msg)
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	c := collect.New(cs)
	c.Msg = msg
	c.Timeout = timeout
	c.Access = collect.AccessSession
	var p *evidence.Package
	if r.Kind == collect.KindNode {
		p, err = c.CollectNode(ctx, r.Target)
	} else {
		p, err = c.Collect(ctx, collect.Request{Input: r.Target, Namespace: r.Namespace, Kind: r.Kind, MaxPods: maxPods})
		if mayBeNode(err, r) {
			n, nodeErr := c.CollectNode(ctx, strings.TrimSpace(r.Target))
			switch {
			case nodeErr == nil:
				p, err = n, nil
			case sessionEnded(nodeErr) || notMember(nodeErr) || collect.Temporary(nodeErr):
				err = nodeErr
			case apierrors.IsForbidden(nodeErr):
				return nil, &Error{Code: CodeAccess, Detail: nodeErr.Error(),
					Text: msg.T("No pod or Deployment has this name, and your user cannot read the nodes of this cluster. Check the name. For a StatefulSet, DaemonSet, Job or CronJob, write the name of one of its pods; for a node, ask for read access to the nodes in Rancher.")}
			}
		}
	}
	if err != nil {
		return nil, explain(err, r, msg)
	}
	c.MarkTimeout(ctx, p)
	c.Stamp(ctx, p, r.Cluster, version)

	res := &Result{Name: report.DirName(p), Summary: report.Markdown(p, loc), Observed: report.Observed(p, loc), Gaps: report.Gaps(p)}
	if res.Evidence, err = report.JSON(p); err != nil {
		return nil, explain(err, r, msg)
	}
	if res.Hypotheses, err = json.Marshal(report.Hypotheses(p)); err != nil {
		return nil, explain(err, r, msg)
	}
	if res.Zip, err = report.Zip(p, loc); err != nil {
		return nil, explain(fmt.Errorf(msg.T("writing package: %w"), err), r, msg)
	}
	return res, nil
}

// mayBeNode tells whether a name that is no pod and no Deployment may be the one of a
// node. An alert about a node only has its name, and the person who pastes it in the page
// does not know the node/<name> form of the CLI.
func mayBeNode(err error, r Request) bool {
	var target *collect.TargetError
	return errors.As(err, &target) && target.NotFound && r.Namespace == "" && !strings.Contains(r.Target, "/") &&
		(r.Kind == "" || r.Kind == collect.KindAuto)
}

// isNode tells whether the person asked for a node, in the menu or as node/<name>.
func isNode(r Request) bool {
	kind, _, _ := collect.KubectlType(r.Target)
	return r.Kind == collect.KindNode || kind == collect.KindNode
}

// sessionEnded: Rancher answers 403, not 401, to a session that ended.
func sessionEnded(err error) bool {
	return err != nil && (apierrors.IsUnauthorized(err) || strings.Contains(err.Error(), "system:unauthenticated"))
}

func notMember(err error) bool {
	return err != nil && strings.Contains(err.Error(), kube.RancherClusterObject)
}

// explain says what the person can do. The hints of the CLI (doctor.AuthHint) name
// commands and the kubeconfig, which do not exist here.
func explain(err error, r Request, msg i18n.Printer) *Error {
	e := &Error{Code: CodeOther, Detail: err.Error()}
	var target *collect.TargetError
	switch {
	case errors.As(err, &target):
		e.Text = collect.TargetHint(err, msg)
		switch {
		case target.NotFound:
			e.Code = CodeNotFound
		case target.Empty && e.Text == "":
			e.Text = msg.T("The name is missing. Write the target as <namespace>/<name>, or only <name>.")
		case target.SearchDenied:
			e.Code = CodeAccess
			e.Text = msg.T("Your user cannot search all the namespaces of this cluster. Write the target with its namespace: <namespace>/<name>.")
		case len(target.Candidates) > 0:
			e.Code = CodeAmbiguous
			e.Text = msg.Tf("More than one namespace has this name. Write the target as <namespace>/<name>. Found: %s", strings.Join(target.Candidates, ", "))
		case len(target.Deployments) > 0:
			e.Code = CodeAmbiguous
			e.Text = msg.Tf("Kubernetes cut the name of this pod, and it may be of more than one Deployment. Write the name of the Deployment. Found: %s", strings.Join(target.Deployments, ", "))
		}
	case sessionEnded(err):
		e.Code = CodeSession
		e.Text = msg.T("Your Rancher session has ended. Log in again and repeat the collection.")
	case notMember(err):
		e.Code = CodeAccess
		e.Text = msg.T("Your user has no access to this cluster in Rancher. Ask to be added to the cluster or to one of its projects.")
	case isNode(r) && apierrors.IsNotFound(err):
		e.Code = CodeNotFound
		e.Text = msg.T("This cluster has no node with this name. It may have been replaced: check the name in the list of nodes.")
	case apierrors.IsForbidden(err):
		e.Code = CodeAccess
		e.Text = msg.T("Your user cannot read this target. Ask for read access to it in Rancher.")
	case collect.Temporary(err):
		e.Code = CodeUnreachable
		e.Text = msg.T("The cluster did not answer through Rancher. Check your network or VPN and whether the cluster is active in Rancher, and try again.")
	}
	return e
}
