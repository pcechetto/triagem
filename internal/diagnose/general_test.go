package diagnose

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

func fixtures(t *testing.T) []string {
	t.Helper()
	dirs, err := os.ReadDir("testdata")
	if err != nil || len(dirs) < 30 {
		t.Fatalf("testdata: %d packages, %v", len(dirs), err)
	}
	names := make([]string, len(dirs))
	for i, d := range dirs {
		names[i] = d.Name()
	}
	return names
}

// cited returns what the citation points to, in the package as it would be written.
func cited(t *testing.T, p *evidence.Package, doc any, c evidence.Citation) string {
	t.Helper()
	if c.File != evidence.EvidenceFile {
		n, err := strconv.Atoi(strings.TrimPrefix(c.Path, "L"))
		for _, f := range p.Files {
			if lines := strings.Split(string(f.Content), "\n"); evidence.RawDir+"/"+f.Name == c.File && err == nil && n > 0 && n <= len(lines) {
				return clip(lines[n-1])
			}
		}
		return "no such line"
	}
	v, err := walk(doc, c.Path)
	if err != nil {
		return err.Error()
	}
	if f, ok := v.(float64); ok {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	return clip(fmt.Sprint(v))
}

// The page of the Rancher extension moves the command of a step to the part for the
// terminal, and finds it only at the end of the step (COMMANDS in view.ts).
func TestCommandsEndTheStep(t *testing.T) {
	command := regexp.MustCompile("`[^/`][^`]*`") // a path is not a command
	atEnd := regexp.MustCompile("(?:, e\\.g\\.|, por exemplo:|:)\\s*`[^`]*`(?:(?:,| and| e)\\s*`[^`]*`)*$")
	steps := 0
	for _, name := range fixtures(t) {
		for _, lang := range []i18n.Lang{i18n.English, i18n.Portuguese} {
			p, _ := load(t, name)
			for _, f := range Run(p, i18n.New(lang)) {
				for _, s := range f.NextSteps {
					if !command.MatchString(s) {
						continue
					}
					if steps++; !atEnd.MatchString(s) {
						t.Errorf("%s, %s: %s", name, f.Code, s)
					}
				}
			}
		}
	}
	if steps < 50 {
		t.Errorf("only %d steps with a command", steps)
	}
}

// The API leaves out what is empty, and what a Kubernetes version does not have. Without
// any one of the fields, no rule may break or cite what is not in the package.
func TestOneFieldLess(t *testing.T) {
	for _, name := range fixtures(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			original, _ := load(t, name)
			data, err := json.Marshal(original)
			if err != nil {
				t.Fatal(err)
			}
			var doc map[string]any
			if err := json.Unmarshal(data, &doc); err != nil {
				t.Fatal(err)
			}
			less := func(path string) {
				defer func() {
					if e := recover(); e != nil {
						t.Errorf("without %s: %v", path, e)
					}
				}()
				data, _ := json.Marshal(doc)
				p := &evidence.Package{}
				if err := json.Unmarshal(data, p); err != nil {
					t.Fatalf("without %s: %v", path, err)
				}
				p.Files = original.Files
				fs := Run(p, en)
				if len(fs) == 0 {
					return
				}
				data, _ = json.Marshal(p)
				var written any
				_ = json.Unmarshal(data, &written)
				for _, f := range fs {
					for _, c := range f.Evidence {
						if got := cited(t, p, written, c); got != c.Value {
							t.Errorf("without %s: %s cites %s %s as %q, and the package has %q", path, f.Code, c.File, c.Path, c.Value, got)
						}
					}
				}
			}
			var each func(path string, v any)
			each = func(path string, v any) {
				switch v := v.(type) {
				case map[string]any:
					for k, x := range v {
						delete(v, k)
						less(path + "/" + k)
						v[k] = x
						each(path+"/"+k, x)
					}
				case []any:
					for i, x := range v {
						each(path+"/"+strconv.Itoa(i), x)
					}
				}
			}
			for _, part := range []string{"pod", "node", "events", "deployment"} {
				each("/"+part, doc[part])
			}
			if doc["pod"] != nil {
				delete(doc, "node") // not read, or not allowed
				less("/node")
			}
		})
	}
}

// Newer events that only look like the ones of a rule change nothing: another reason,
// another object, or the same words in an event that is not a warning.
func TestEventsThatOnlyLookAlike(t *testing.T) {
	for name, change := range map[string]func(*evidence.Event) bool{
		"another reason": func(e *evidence.Event) bool {
			e.Reason = "Other"
			return !strings.HasPrefix(e.Object, "PersistentVolumeClaim/") // any warning of a claim says why it waits
		},
		"another object": func(e *evidence.Event) bool { e.Object = "Pod/another"; return true },
		"not a warning":  func(e *evidence.Event) bool { was := e.Type; e.Type = "Normal"; return was == "Warning" },
	} {
		for _, fixture := range fixtures(t) {
			t.Run(name+"/"+fixture, func(t *testing.T) {
				if name == "not a warning" && fixture == "32-volume-mounted-later" {
					t.Skip("any FailedMount after the sandbox shows that it existed, and Kubernetes only records it as a warning")
				}
				p, _ := load(t, fixture)
				want := Run(p, en)
				q, _ := load(t, fixture)
				later := q.CollectedAt.Add(-time.Millisecond)
				for _, e := range slices.Clone(q.Events) {
					if change(&e) {
						e.FirstSeen, e.LastSeen, e.Count = &later, &later, 99
						q.Events = append(q.Events, e)
					}
				}
				got := Run(q, en)
				if len(got) != len(want) {
					t.Fatalf("hypotheses %v, want %v", codes(got), codes(want))
				}
				for i := range want {
					if !reflect.DeepEqual(got[i], want[i]) {
						t.Errorf("got  %+v\nwant %+v", got[i], want[i])
					}
				}
			})
		}
	}
}

// The order of the lists, and conditions that no rule knows, change nothing either.
func TestOrderAndOtherConditions(t *testing.T) {
	unknown := func(cs []evidence.Condition) []evidence.Condition {
		out := []evidence.Condition{}
		old := evidenceTime.Add(-1000 * time.Hour)
		for _, c := range cs {
			c.Type, c.LastTransition = "example.com/"+c.Type, &old
			out = append(out, c)
		}
		return append(out, cs...)
	}
	for name, change := range map[string]func(*evidence.Package){
		"events in the opposite order": func(p *evidence.Package) {
			slices.SortStableFunc(p.Events, func(a, b evidence.Event) int { return b.At().Compare(a.At()) })
		},
		"conditions in the opposite order": func(p *evidence.Package) {
			if p.Pod != nil {
				slices.Reverse(p.Pod.Conditions)
			}
		},
		"unknown conditions": func(p *evidence.Package) {
			if p.Pod != nil {
				p.Pod.Conditions = unknown(p.Pod.Conditions)
			}
			if p.Node != nil {
				p.Node.Conditions = unknown(p.Node.Conditions)
			}
		},
	} {
		for _, fixture := range fixtures(t) {
			t.Run(name+"/"+fixture, func(t *testing.T) {
				p, _ := load(t, fixture)
				want := Run(p, en)
				q, _ := load(t, fixture)
				change(q)
				got := Run(q, en)
				if !slices.Equal(codes(got), codes(want)) {
					t.Fatalf("hypotheses %v, want %v", codes(got), codes(want))
				}
				for i := range want {
					if got[i].Text != want[i].Text || len(got[i].Evidence) != len(want[i].Evidence) {
						t.Errorf("got  %+v\nwant %+v", got[i], want[i])
					}
				}
			})
		}
	}
}

func TestCitationErrors(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(evidence.EvidenceFile, `{"list":["a","b"],"n":1}`)
	write("app.log", "one\ntwo\n")
	for _, c := range []struct{ file, path, want string }{
		{evidence.EvidenceFile, "/list/0", "a"}, {evidence.EvidenceFile, "/list/1", "b"}, {evidence.EvidenceFile, "/n", "1"},
		{evidence.EvidenceFile, "/list/2", ""}, {evidence.EvidenceFile, "/list/-1", ""}, {evidence.EvidenceFile, "/list/x", ""},
		{evidence.EvidenceFile, "/list", ""}, {evidence.EvidenceFile, "/none", ""}, {evidence.EvidenceFile, "/n/0", ""}, {evidence.EvidenceFile, "list", ""},
		{"app.log", "L1", "one"}, {"app.log", "L2", "two"},
		{"app.log", "L0", ""}, {"app.log", "L3", ""}, {"app.log", "L-1", ""}, {"app.log", "1", ""}, {"app.log", "Lx", ""}, {"none.log", "L1", ""},
	} {
		got, err := Resolve(dir, evidence.Citation{File: c.file, Path: c.path})
		if got != c.want || (err != nil) != (c.want == "") {
			t.Errorf("%s %s = %q, %v; want %q", c.file, c.path, got, err, c.want)
		}
	}
}

func TestClip(t *testing.T) {
	long := strings.Repeat("ã", 200)
	for in, want := range map[string]string{" a\nb ": "a b", long: long, long + "b": long + "…"} {
		if got := clip(in); got != want {
			t.Errorf("clip(%q) = %q", in, got)
		}
	}
}

func TestMinutes(t *testing.T) {
	for d, want := range map[time.Duration]string{
		59 * time.Second: "<1 min", time.Minute: "1 min", 59*time.Minute + 59*time.Second: "59 min", time.Hour: "1 h 0 min",
		47*time.Hour + 59*time.Minute: "47 h 59 min", 48 * time.Hour: "2 d 0 h", 73 * time.Hour: "3 d 1 h",
	} {
		if got := minutes(d); got != want {
			t.Errorf("minutes(%s) = %q, want %q", d, got, want)
		}
	}
}

// only returns the single hypothesis of the package.
func only(t *testing.T, p *evidence.Package, code string) evidence.Finding {
	t.Helper()
	fs := Run(p, en)
	if len(fs) != 1 || fs[0].Code != code {
		t.Fatalf("hypotheses %v, want only %s", codes(fs), code)
	}
	return fs[0]
}

// What the registry, or the way to it, answers for an image that cannot be pulled.
func TestImagePullCauses(t *testing.T) {
	const (
		noImage   = "the registry does not have the image"
		otherArch = "but not for the architecture of the node"
		refused   = "the registry refused to serve the image"
		noWay     = "the node could not reach the registry"
		limited   = "limited the pulls"
		noName    = "the registry does not have the repository of the image"
		unknown   = "cannot be pulled (ImagePullBackOff)"
	)
	for message, want := range map[string]string{
		"failed to resolve reference \"r.example/app:1\": r.example/app:1: not found":                                                                   noImage,
		"manifest unknown: manifest unknown":                                                                                                            noImage,
		"failed to pull and unpack image \"r.example/app:1\": no match for platform in manifest: not found":                                             otherArch,
		"no matching manifest for linux/arm64/v8 in the manifest list entries":                                                                          otherArch,
		"choosing image instance: no image found in image index for architecture \"arm64\", variant \"v8\", OS \"linux\"":                               otherArch,
		"failed to authorize: failed to fetch oauth token: unexpected status: 401 Unauthorized":                                                         refused,
		"pull access denied, repository does not exist or may require authorization":                                                                    refused,
		"no basic auth credentials: authentication required":                                                                                            refused,
		"unexpected status from HEAD request to https://r.example/v2/app/manifests/1: 403 Forbidden":                                                    refused,
		"dial tcp: lookup r.example on 10.0.0.2:53: no such host":                                                                                       noWay,
		"Get \"https://r.example/v2/\": net/http: TLS handshake: read: i/o timeout":                                                                     noWay,
		"proxyconnect tcp: connect: connection refused":                                                                                                 noWay,
		"remote error: tls: handshake failure":                                                                                                          noWay,
		"dial tcp 10.0.0.9:443: connect: no route to host":                                                                                              noWay,
		"toomanyrequests: You have reached your pull rate limit":                                                                                        limited,
		"failed to copy: httpReadSeeker: failed open: unexpected status code https://r.example/v2/app/manifests/1: 429 Too Many Requests":               limited,
		"failed to authorize: failed to fetch anonymous token: unexpected status from GET request to https://auth.example/token: 429 Too Many Requests": limited,
		"{\"errors\":[{\"code\":\"TOOMANYREQUESTS\",\"message\":\"slow down\"}]}":                                                                       limited,
		"name unknown: Repository \"app\" not found":                                                                                                    noName,
		"reading manifest 1 in r.example/app: name unknown: repository name not known to registry":                                                      noName,
		"failed to resolve reference \"r.example/app:1\": unexpected status: 404: {\"errors\":[{\"code\":\"NAME_UNKNOWN\"}]}: not found":                noName,
		"": unknown,
	} {
		container := evidence.Container{Name: "app", Image: "r.example/app:1", State: evidence.State{Type: "waiting", Reason: "ImagePullBackOff"}}
		inState, inEvent := pod(container), pod(container)
		inState.Pod.Containers[0].State.Message = message
		inEvent.Events = []evidence.Event{warning("Failed", `Failed to pull image "r.example/app:1": `+message)}
		for where, p := range map[string]*evidence.Package{"state": inState, "event": inEvent} {
			f := only(t, p, evidence.FindingImagePullFailing)
			if !strings.Contains(f.Text, want) || message != "" && !hasCitation(f, evidence.EvidenceFile, clip(message)) {
				t.Errorf("%q in the %s: %s\n%+v", message, where, f.Text, f.Evidence)
			}
		}
	}
}

// Some registries give the same answer for an image that does not exist and for a pull
// without credentials.
func TestImagePullAmbiguousRefusal(t *testing.T) {
	const name, check = "is the same when the name of the image is wrong", "`docker manifest inspect r.example/app:1`"
	for message, ambiguous := range map[string]bool{
		"pull access denied, repository does not exist or may require authorization: server message: insufficient_scope: authorization failed": true,
		"pull access denied for r.example/app, repository does not exist or may require 'docker login'":                                        true,
		"pull access denied": false,
		"pull access denied, repository does not exist or may require authorization: authorization failed: no basic auth credentials": false,
		"failed to authorize: failed to fetch oauth token: unexpected status: 401 Unauthorized":                                       false,
	} {
		p := pod(evidence.Container{Name: "app", Image: "r.example/app:1", State: evidence.State{Type: "waiting", Reason: "ImagePullBackOff", Message: message}})
		f := only(t, p, evidence.FindingImagePullFailing)
		if strings.Contains(f.Text, name) != ambiguous || hasStep(f, check) != ambiguous {
			t.Errorf("%q: %s\n%q", message, f.Text, f.NextSteps)
		}
		if !strings.Contains(f.Text, "the pull credentials (imagePullSecrets) are") || !hasStep(f, "imagePullSecrets") || !hasStep(f, "holds valid credentials") {
			t.Errorf("%q: nothing about the credentials: %s\n%q", message, f.Text, f.NextSteps)
		}
	}
}

// A name in the error is not a cause, and the same word on its own is.
func TestImagePullNamesAreNotCauses(t *testing.T) {
	const (
		noImage = "the registry does not have the image"
		refused = "the registry refused to serve the image"
		noWay   = "the node could not reach the registry"
		unknown = "cannot be pulled (ImagePullBackOff)"
	)
	const slow = ": received unexpected HTTP status: 500 Internal Server Error"
	digest := "sha256:" + strings.Repeat("0403", 16)
	for _, c := range []struct{ image, message, want string }{
		{"r.example/auth-denied:1", `failed to resolve reference "r.example/auth-denied:1"` + slow, unknown},
		{"r.example/denied:1", `r.example/denied:1` + slow, unknown},
		{"r.example/denied", `failed to resolve reference "docker.io/r.example/denied:latest"` + slow, unknown},
		{"denied-page:1", `Back-off pulling image "denied-page:1"` + slow, unknown},
		{"toomanyrequests:1", `Back-off pulling image "toomanyrequests:1"` + slow, unknown},
		{"r.example/toomanyrequests", `reading manifest latest in r.example/toomanyrequests` + slow, unknown},
		{"r.example/name_unknown:1", `Back-off pulling image "r.example/name_unknown:1"` + slow, unknown},
		{"denied:1", `Back-off pulling image "denied:1"` + slow, unknown},
		{"r.example/app:denied", `r.example/app:denied` + slow, unknown},
		{"r.example/unauthorized/app:1", `Get "https://r.example/v2/unauthorized/app/manifests/1"` + slow, unknown},
		{"r.example/unauthorized.page:1", `reading manifest 1 in r.example/unauthorized.page` + slow, unknown},
		{"r.example/app:1.403", `r.example/app:1.403` + slow, unknown},
		{"r.example/error:403", `r.example/error:403` + slow, unknown},
		{"r.example:403/app:1", `dial tcp 10.0.0.9:403: connect: connection refused`, noWay},
		{"r.example/app@" + digest, `r.example/app@` + digest + slow, unknown},
		{"r.example/app:1", `unexpected commit size 403, expected 500`, unknown},
		{"r.example/app:403", `unexpected status code [manifests 403]: 500 Internal Server Error`, unknown},
		{"r.example/haproxy-tls:1.2", `r.example/haproxy-tls:1.2` + slow, unknown},
		{"r.example/haproxy-tls", `reading manifest latest in r.example/haproxy-tls` + slow, unknown},
		{"r.example/auth-denied:1", `r.example/auth-denied:1: not found`, noImage},
		{"r.example/auth-denied:1", `Get "https://r.example/v2/": dial tcp 10.0.0.9:443: i/o timeout`, noWay},

		{"r.example/app:1", `denied: requested access to the resource is denied`, refused},
		{"r.example/app:1", `{"errors":[{"code":"DENIED","message":"no"}]}`, refused},
		{"r.example/app:1", `{\"errors\":[{\"code\":\"UNAUTHORIZED\"}]}`, refused},
		{"r.example/app:1", `the request was denied.`, refused},
		{"r.example/app:1", `unauthorized: the credentials are not valid`, refused},
		{"r.example/app:1", `{"error":"unauthorized_client"}`, refused},
		{"r.example/app:1", `{"error":"access_denied"}`, refused},
		{"r.example/app:1", `<Error><Code>AccessDenied</Code></Error>`, refused},
		{"r.example/app:1", `api error AccessDeniedException: no permission`, refused},
		{"r.example/app:1", `rpc error: code = PermissionDenied desc = failed to pull`, refused},
		{"r.example/app:1", `"status": "PERMISSION_DENIED"`, refused},
		{"r.example/app:1", `unexpected status code [manifests 1]: 403 Forbidden`, refused},
		{"r.example/app:1", `unexpected status from HEAD request to https://r.example/v2/app/manifests/1: 403`, refused},
		{"r.example/app:1", `unexpected status from HEAD request to https://r.example/v2/app/manifests/1: 403 `, refused},
		{"r.example/app:1", `ErrImagePull: "unexpected status from GET request to https://r.example/v2/app/manifests/1: 403"`, refused},
		{"r.example/app:1", `invalid status code from registry 403 (Forbidden)`, refused},
		{"r.example/app:1", `Invalid status code returned when fetching blob 403 (Forbidden)`, refused},
		{"r.example/app:1", `StatusCode: 403, ""`, refused},
		{"r.example/app:1", `received unexpected HTTP status: 403`, refused},
		{"r.example/app:1", `error parsing HTTP 403 response body`, refused},
		{"r.example/app:1", `{"code":403}`, refused},
		{"r.example/app:1", `{\"code\": 403}`, refused},
		{"r.example/app:1", `failed with status=403`, refused},
		{"r.example/app:1", `tls: failed to verify certificate`, "refused the TLS certificate"},
	} {
		p := pod(evidence.Container{Name: "app", Image: c.image, State: evidence.State{Type: "waiting", Reason: "ImagePullBackOff", Message: c.message}})
		if f := only(t, p, evidence.FindingImagePullFailing); !strings.Contains(f.Text, c.want) {
			t.Errorf("%s, %q: %s", c.image, c.message, f.Text)
		}
	}
}

// client-go writes many similar errors in one event, and starts it with other words.
func TestImagePullCauseInACombinedEvent(t *testing.T) {
	p := pod(evidence.Container{Name: "app", Image: "r.example/app:1", State: evidence.State{Type: "waiting", Reason: "ImagePullBackOff", Message: `Back-off pulling image "r.example/app:1"`}})
	message := evidence.CombinedEvents + `Failed to pull image "r.example/app:1": read udp 10.0.0.1:4242->10.0.0.2:53: i/o timeout`
	p.Events = []evidence.Event{warning("Failed", message)}
	f := only(t, p, evidence.FindingImagePullFailing)
	if !strings.Contains(f.Text, "could not reach the registry") || !hasCitation(f, evidence.EvidenceFile, message) {
		t.Errorf("%s\n%+v", f.Text, f.Evidence)
	}
}

// The cause may be in the state of the container while the event does not tell it.
func TestImagePullCauseOnlyInTheState(t *testing.T) {
	p := pod(evidence.Container{Name: "app", Image: "r.example/app:1", State: evidence.State{Type: "waiting", Reason: "ErrImagePull", Message: "manifest unknown"}})
	p.Events = []evidence.Event{warning("Failed", `Failed to pull image "r.example/app:1": canceled`)}
	if f := only(t, p, evidence.FindingImagePullFailing); !strings.Contains(f.Text, "does not have the image") {
		t.Error(f.Text)
	}
}

// The reason that rules out the most nodes comes first, and each kind of reason once.
func TestSchedulerReasonsInOrder(t *testing.T) {
	p := pendingOn("0/9 nodes are available: 1 node(s) had untolerated taint(s), 2 Insufficient cpu, 1 node(s) were unschedulable, 5 Insufficient memory.")
	p.Pod.Containers = []evidence.Container{{Name: "a", Requests: map[string]string{"cpu": "2"}}, {Name: "b", Requests: map[string]string{"cpu": "1"}}}
	f := only(t, p, evidence.FindingPodUnschedulable)
	at := -1
	for _, want := range []string{"the pod cannot be scheduled", "do not have enough free memory", "more cpu than the nodes have free (a=2, b=1)", "taints the pod does not tolerate", "some nodes are cordoned"} {
		i := strings.Index(f.Text, want)
		if i <= at {
			t.Fatalf("%q is missing or out of order: %s", want, f.Text)
		}
		at = i
	}
	if hasStep(f, "describe pod") {
		t.Errorf("a generic step, and the reasons have their own: %q", f.NextSteps)
	}

	f = only(t, pendingOn("0/3 nodes are available: 1 node(s) didn't find available persistent volumes to bind, 2 node(s) had no available volume zone."), evidence.FindingPodUnschedulable)
	if strings.Count(f.Text, "PersistentVolumeClaim of the pod is not bound") != 1 {
		t.Errorf("the same reason twice: %s", f.Text)
	}

	// A message that is not known still gets a text and a step.
	f = only(t, pendingOn("no nodes available to schedule pods"), evidence.FindingPodUnschedulable)
	if !strings.HasSuffix(f.Text, "the pod cannot be scheduled: no nodes available to schedule pods") || !hasStep(f, "describe pod x") {
		t.Errorf("%s\n%q", f.Text, f.NextSteps)
	}
	// So does an event without the condition.
	p = pod(evidence.Container{Name: "a"})
	p.Pod.NodeName, p.Pod.Conditions = "", nil
	p.Events = []evidence.Event{warning("FailedScheduling", "0/1 nodes are available: 1 Insufficient cpu.")}
	if f = only(t, p, evidence.FindingPodUnschedulable); !strings.Contains(f.Text, "enough free cpu") {
		t.Error(f.Text)
	}
}

// Only PodScheduled=False with the reason Unschedulable means that no node takes the pod.
func TestOtherConditions(t *testing.T) {
	for _, c := range []evidence.Condition{
		{Type: "PodScheduled", Status: "False", Reason: "SchedulingGated", Message: "waiting for a gate"},
		{Type: "PodScheduled", Status: "True", Reason: "Unschedulable", Message: "old"},
		{Type: "Ready", Status: "False", Reason: "Unschedulable", Message: "other"},
	} {
		p := pendingOn("")
		p.Pod.Conditions = []evidence.Condition{c}
		if fs := Run(p, en); len(fs) != 0 {
			t.Errorf("%+v: %v", c, codes(fs))
		}
	}
}

func TestEvictionWithoutMessage(t *testing.T) {
	// The message may be only in the event.
	p := evicted("")
	p.Events = []evidence.Event{warning("Evicted", "The node was low on resource: memory. Container app was using 300Mi, request is 0.")}
	f := only(t, p, evidence.FindingPodEvicted)
	if !strings.Contains(f.Text, "ran low on memory") || !hasCitation(f, evidence.EvidenceFile, "Container app was using 300Mi") || !hasCitation(f, evidence.EvidenceFile, "n1") {
		t.Errorf("%s\n%+v", f.Text, f.Evidence)
	}
	// Or in neither.
	f = only(t, evicted(""), evidence.FindingPodEvicted)
	if !hasStep(f, "describe node n1") {
		t.Errorf("no step for the node: %q", f.NextSteps)
	}
	p = evicted("some other reason")
	p.Pod.NodeName = ""
	if f = only(t, p, evidence.FindingPodEvicted); hasStep(f, "describe node") || !strings.Contains(f.Text, "some other reason") {
		t.Errorf("a step for a node without a name: %s %q", f.Text, f.NextSteps)
	}
	// The condition that explains it, when the node still has it.
	low := "The node was low on resource: memory."
	f = only(t, evicted(low, evidence.Condition{Type: "MemoryPressure", Status: "True"}), evidence.FindingPodEvicted)
	if !hasCitation(f, evidence.EvidenceFile, "MemoryPressure") {
		t.Errorf("without the condition of the node: %+v", f.Evidence)
	}
	p = evicted(low)
	p.Node = nil
	only(t, p, evidence.FindingPodEvicted)
	// A resource that has no condition cites none.
	f = only(t, evicted("The node was low on resource: inodes.", evidence.Condition{Type: "Ready", Status: "True"}), evidence.FindingPodEvicted)
	if hasCitation(f, evidence.EvidenceFile, "Ready") || hasCitation(f, evidence.EvidenceFile, "True") {
		t.Errorf("cites a condition that explains nothing: %+v", f.Evidence)
	}
}

func TestClaimMessages(t *testing.T) {
	event := func(typ, reason, message string) evidence.Event {
		return evidence.Event{Object: "PersistentVolumeClaim/data", Type: typ, Reason: reason, Message: message, Count: 1}
	}
	claim := evidence.Claim{Name: "data", Volume: "d", Phase: "Pending"}
	withClass := claim
	withClass.StorageClass = "fast"
	lost := evidence.Claim{Name: "data", Volume: "d", Phase: "Lost", VolumeName: "pv-1"}
	for _, c := range []struct {
		name  string
		claim evidence.Claim
		event *evidence.Event
		want  string
	}{
		{"no class at all", claim, new(event("Normal", "FailedBinding", "no persistent volumes available for this claim and no storage class is set")), "has no StorageClass, the cluster has no default one"},
		{"the class came later", withClass, new(event("Normal", "FailedBinding", "no persistent volumes available for this claim and no storage class is set")), "is still Pending"},
		{"the provisioner failed", withClass, new(event("Warning", "ProvisioningFailed", "quota exceeded")), "StorageClass fast failed to create the volume of PersistentVolumeClaim data (quota exceeded)"},
		{"lost volume", lost, nil, "lost its PersistentVolume pv-1"},
	} {
		p := pod(evidence.Container{Name: "db", State: evidence.State{Type: "unknown"}})
		p.Pod.Claims = []evidence.Claim{c.claim}
		if c.event != nil {
			p.Events = []evidence.Event{*c.event}
		}
		f := only(t, p, evidence.FindingVolumeClaimNotBound)
		if !strings.Contains(f.Text, c.want) || c.claim.VolumeName != "" && (!hasCitation(f, evidence.EvidenceFile, "pv-1") || !hasStep(f, "get pv pv-1")) {
			t.Errorf("%s: %s\n%+v\n%q", c.name, f.Text, f.Evidence, f.NextSteps)
		}
	}
	// Pending without an event, or an event of another kind, may just be new.
	for _, events := range [][]evidence.Event{nil, {event("Normal", "WaitForFirstConsumer", "waiting for first consumer")}} {
		p := pod(evidence.Container{Name: "db", State: evidence.State{Type: "unknown"}})
		p.Pod.Claims, p.Events = []evidence.Claim{claim}, events
		if fs := Run(p, en); len(fs) != 0 {
			t.Errorf("%v: %v", events, codes(fs))
		}
	}
}

// The pod that holds a volume: one on a lost node explains the wait better than one that
// is ending, and this one better than the others.
func TestWhoHoldsTheVolume(t *testing.T) {
	ending := evidenceTime.Add(-time.Minute)
	normal := evidence.Holder{Pod: "normal", Owner: "StatefulSet/db", Node: "n2", NodeReady: "True"}
	leaving := evidence.Holder{Pod: "leaving", Node: "n3", NodeReady: "True", DeletionTimestamp: &ending}
	lost := evidence.Holder{Pod: "lost", Node: "n4", NodeReady: "Unknown"}
	for _, c := range []struct {
		holders []evidence.Holder
		want    string
	}{
		{[]evidence.Holder{normal}, "attached to node n2 for pod normal (StatefulSet/db)"},
		{[]evidence.Holder{normal, leaving}, "attached to node n3 until pod leaving, which is being deleted, ends"},
		{[]evidence.Holder{normal, leaving, lost}, "attached to node n4 for pod lost, and that node lost contact"},
		{[]evidence.Holder{lost, leaving}, "attached to node n4 for pod lost, and that node lost contact"},
	} {
		p := pod(evidence.Container{Name: "db", State: evidence.State{Type: "waiting", Reason: "ContainerCreating"}})
		p.Pod.Claims = []evidence.Claim{{Name: "data", Volume: "d", Phase: "Bound", VolumeName: "pv-1", HeldBy: c.holders}}
		p.Events = []evidence.Event{warning("FailedAttachVolume", `Multi-Attach error for volume "pv-1" Volume is already exclusively attached to one node and can't be attached to another`)}
		f := only(t, p, evidence.FindingVolumeNotMounting)
		if !strings.Contains(f.Text, c.want) || strings.Contains(f.Text, "failed attempts") {
			t.Errorf("want %q: %s", c.want, f.Text)
		}
		for _, h := range c.holders { // cites only the one of the text
			if hasCitation(f, evidence.EvidenceFile, h.Node) != strings.Contains(c.want, h.Node) {
				t.Errorf("node %s of pod %s in the evidence: %+v", h.Node, h.Pod, f.Evidence)
			}
		}
	}
}

func TestInitContainerFromOneMinute(t *testing.T) {
	for running, want := range map[time.Duration]int{59 * time.Second: 0, time.Minute: 1} {
		start := evidenceTime.Add(-running)
		p := pod(evidence.Container{Name: "wait", Init: true, State: evidence.State{Type: "running", StartedAt: &start}},
			evidence.Container{Name: "next", Init: true, State: evidence.State{Type: "waiting", Reason: "PodInitializing"}},
			evidence.Container{Name: "failed", State: evidence.State{Type: "waiting", Reason: "Other"}},
			evidence.Container{Name: "app", State: evidence.State{Type: "waiting", Reason: "PodInitializing"}})
		p.Pod.Phase = "Pending"
		p.Pod.Conditions = []evidence.Condition{{Type: "Ready", Status: "False", Message: "not ready"}, {Type: "Initialized", Status: "False", Message: "incomplete: [wait]"}}
		fs := Run(p, en)
		if len(fs) != want {
			t.Fatalf("%s: %v", running, codes(fs))
		}
		if want == 1 && (!hasCitation(fs[0], evidence.EvidenceFile, "incomplete: [wait]") || !slices.ContainsFunc(fs[0].Evidence, func(c evidence.Citation) bool { return c.Path == "/pod/containers/3/state/reason" }) || hasCitation(fs[0], evidence.EvidenceFile, "Other") || hasCitation(fs[0], evidence.EvidenceFile, "not ready")) {
			t.Errorf("evidence: %+v", fs[0].Evidence)
		}
	}
}

// A node that is full of pods did not run out of addresses before its limit.
func TestFullNodeWithoutAddresses(t *testing.T) {
	for used, want := range map[string]bool{"109": true, "110": false} {
		p := pod(evidence.Container{Name: "app", State: evidence.State{Type: "waiting", Reason: "ContainerCreating"}})
		p.Node = &evidence.Node{Name: "n1", Allocation: []evidence.Allocation{{Resource: "pods", Requests: used, Allocatable: "110"}, {Resource: "other", Requests: "1", Allocatable: "2"}}}
		p.Events = []evidence.Event{warning("FailedCreatePodSandBox", `Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "1": plugin type="aws-cni" name="aws-cni" failed (add): add cmd: failed to assign an IP address to container`)}
		f := only(t, p, evidence.FindingPodSandboxFailing)
		if strings.Contains(f.Text, "before that limit") != want || strings.Count(f.Text, "pods it accepts") > 1 || !hasCitation(f, evidence.EvidenceFile, "ContainerCreating") {
			t.Errorf("%s of 110 pods: %s", used, f.Text)
		}
	}
}

// What is not in the evidence of a loop: values that the package has for another reason.
func TestLoopEvidence(t *testing.T) {
	loop := evidence.State{Type: "waiting", Reason: "CrashLoopBackOff"}
	for _, state := range []evidence.State{{Type: "waiting", Reason: "ContainerCreating"}, {Type: "unknown", Reason: "CrashLoopBackOff"}} {
		for _, code := range []int32{0, 1} {
			p := pod(evidence.Container{Name: "app", RestartCount: 3, State: state, LastTermination: ran(time.Second, code)})
			if fs := Run(p, en); len(fs) != 0 {
				t.Errorf("%+v, code %d: %v", state, code, codes(fs))
			}
		}
	}
	for code, want := range map[int32]string{0: evidence.FindingContainerCompletesInLoop, 1: evidence.FindingContainerCrashing} {
		run := ran(time.Second, code)
		run.Reason = "Finished"
		p := pod(evidence.Container{Name: "app", RestartCount: 3, State: loop, LastTermination: run})
		p.AddFile("logs/app.log", []byte("2026-12-16T11:59:00Z ERROR: from the current log\n"))
		f := only(t, p, want)
		if !hasCitation(f, evidence.EvidenceFile, "Finished") || !hasCitation(f, "raw/logs/app.log", "from the current log") || !strings.Contains(f.Text, "of the last run is: ERROR: from the current log") {
			t.Errorf("code %d: %s\n%+v", code, f.Text, f.Evidence)
		}
		if hasStep(f, "environment variable") {
			t.Errorf("a step about variables, and the container has none: %q", f.NextSteps)
		}
	}
}

// Between two ends the container of a loop is running, and the collection may be made then.
func TestLoopThatIsUp(t *testing.T) {
	at := func(ago, lasted time.Duration, code int32) *evidence.Termination {
		end := evidenceTime.Add(-ago)
		start := end.Add(-lasted)
		return &evidence.Termination{Reason: "Error", ExitCode: code, StartedAt: &start, FinishedAt: &end}
	}
	const crash, completes = evidence.FindingContainerCrashing, evidence.FindingContainerCompletesInLoop
	for name, c := range map[string]struct {
		restarts int32
		last     *evidence.Termination
		deleting bool
		want     string
	}{
		"crashes":                 {4, at(20*time.Second, time.Minute, 1), false, crash},
		"completes":               {4, at(20*time.Second, time.Minute, 0), false, completes},
		"clock of the node ahead": {4, at(-time.Minute, time.Minute, 1), false, crash},
		"one restart":             {1, at(20*time.Second, time.Minute, 1), false, ""},
		"ended long ago":          {4, at(2*time.Hour, time.Minute, 1), false, ""},
		"the last run was long":   {4, at(20*time.Second, 30*time.Hour, 1), false, ""},
		"being deleted":           {4, at(20*time.Second, time.Minute, 1), true, ""},
	} {
		p := pod(evidence.Container{Name: "app", RestartCount: c.restarts, State: evidence.State{Type: "running"}, LastTermination: c.last})
		if c.deleting {
			p.Pod.DeletionTimestamp = &evidenceTime
		}
		p.AddFile("logs/app.log", []byte("2026-12-16T11:59:00Z ERROR: from the run that is up\n"))
		p.AddFile("logs/app.previous.log", []byte("2026-12-16T11:58:00Z ERROR: from the run that ended\n"))
		if c.want == "" {
			if fs := Run(p, en); len(fs) != 0 {
				t.Errorf("%s: %v", name, codes(fs))
			}
			continue
		}
		f := only(t, p, c.want)
		if !strings.Contains(f.Text, "; it is running now, after 4 restarts, and its last end was ") || !hasCitation(f, "raw/logs/app.previous.log", "from the run that ended") ||
			hasCitation(f, "raw/logs/app.log", "from the run that is up") || !hasCitation(f, evidence.EvidenceFile, "running") {
			t.Errorf("%s: %s\n%+v", name, f.Text, f.Evidence)
		}
	}
}

// 126 and 127 come from a shell, which names the command in one of the last lines of the log.
// The line has no error pattern.
func TestCommandOfTheShell(t *testing.T) {
	for code, c := range map[int32]struct{ want, line string }{
		126: {": a command that it ran is not executable", "sh: /app/run: Permission denied"},
		127: {": a command that it ran was not found", "sh: psqlx: not found"},
	} {
		p := pod(evidence.Container{Name: "app", RestartCount: 4, State: evidence.State{Type: "waiting", Reason: "CrashLoopBackOff"}, LastTermination: ran(time.Second, code)})
		p.AddFile("logs/app.previous.log", []byte("2026-12-16T11:58:00Z starting\n2026-12-16T11:58:01Z "+c.line+"\n"))
		f := only(t, p, evidence.FindingContainerCrashing)
		if !strings.Contains(f.Text, c.want+"; its log says: "+c.line) || !hasCitation(f, "raw/logs/app.previous.log", c.line) {
			t.Errorf("code %d: %s\n%+v", code, f.Text, f.Evidence)
		}
		p = pod(evidence.Container{Name: "app", State: evidence.State{Type: "terminated", Termination: ran(time.Second, code)}})
		p.Pod.Phase = "Failed"
		p.AddFile("logs/app.log", []byte(c.line+"\n"))
		f = only(t, p, evidence.FindingContainerExitedWithError)
		if !strings.Contains(f.Text, c.want+"; its log says: "+c.line) || !hasCitation(f, "raw/logs/app.log", c.line) {
			t.Errorf("code %d, not restarted: %s\n%+v", code, f.Text, f.Evidence)
		}
	}
}

// A pod being deleted is out of its Services because of that, not of the probe.
func TestReadinessOfADeletedPod(t *testing.T) {
	p := pod(evidence.Container{Name: "app", State: evidence.State{Type: "running"}, Probes: []evidence.Probe{{Type: "readiness", Action: "httpGet http :80/"}}})
	p.Events = []evidence.Event{warning("Unhealthy", "Readiness probe failed: connection refused")}
	only(t, p, evidence.FindingReadinessProbeFailing)
	p.Pod.DeletionTimestamp = &evidenceTime
	if fs := Run(p, en); len(fs) != 0 {
		t.Errorf("being deleted: %v", codes(fs))
	}
}

// An exec probe such as test -f fails without a word.
func TestProbeWithoutAMessage(t *testing.T) {
	p := pod(evidence.Container{Name: "app", State: evidence.State{Type: "running"}, Probes: []evidence.Probe{{Type: "readiness", Action: "exec test -f /tmp/ok"}}})
	for _, m := range []string{"Readiness probe failed: ", "Readiness probe failed:"} {
		p.Events = []evidence.Event{warning("Unhealthy", m)}
		if f := only(t, p, evidence.FindingReadinessProbeFailing); !strings.Contains(f.Text, "probe fails (the command of the probe wrote nothing)") {
			t.Errorf("%q: %s", m, f.Text)
		}
	}
}

func TestReadinessEvidence(t *testing.T) {
	p := pod(evidence.Container{Name: "app", State: evidence.State{Type: "running"}, Probes: []evidence.Probe{{Type: "readiness", Action: "httpGet http :80/"}}})
	p.Pod.Conditions = []evidence.Condition{{Type: "Initialized", Status: "True"}, {Type: "Other", Status: "False"}, {Type: "Ready", Status: "False"}}
	p.Events = []evidence.Event{warning("Unhealthy", "Readiness probe failed: HTTP probe failed with statuscode: 500")}
	f := only(t, p, evidence.FindingReadinessProbeFailing)
	var conditions []string
	for _, c := range f.Evidence {
		if strings.HasPrefix(c.Path, "/pod/conditions/") {
			conditions = append(conditions, c.Path)
		}
	}
	if !slices.Equal(conditions, []string{"/pod/conditions/2/status"}) {
		t.Errorf("conditions cited: %v", conditions)
	}
}

// The run that counts is the one that just ended, not the one before it.
func TestProbeAndTheRunThatJustEnded(t *testing.T) {
	probe := []evidence.Probe{{Type: "liveness", Action: "httpGet http :8080/health", Period: 10, FailureThreshold: 3}} // kills after 20 s
	short, long := ran(5*time.Second, 137), ran(time.Minute, 137)
	for _, c := range []struct {
		before, now *evidence.Termination
		want        string
	}{{long, short, evidence.FindingContainerCrashing}, {short, long, evidence.FindingLivenessProbeFailing}} {
		p := pod(evidence.Container{Name: "app", RestartCount: 4, LastTermination: c.before, Probes: probe, State: evidence.State{Type: "terminated", Reason: "Error", Termination: c.now}})
		p.Events = []evidence.Event{warning("Unhealthy", "Liveness probe failed: connection refused")}
		only(t, p, c.want)
	}
	// Without a log, the text does not promise a line of it.
	p := pod(evidence.Container{Name: "app", RestartCount: 4, LastTermination: ran(time.Second, 1), State: evidence.State{Type: "terminated", Reason: "Error", Termination: ran(time.Second, 1)}})
	if f := only(t, p, evidence.FindingContainerCrashing); !strings.Contains(f.Text, "the package has no log line from it") {
		t.Error(f.Text)
	}
}

func TestVolumeAttempts(t *testing.T) {
	for count, want := range map[int32]bool{1: false, 2: true} {
		p := pod(evidence.Container{Name: "db", State: evidence.State{Type: "waiting", Reason: "ContainerCreating"}})
		p.Events = []evidence.Event{warning("FailedMount", `MountVolume.SetUp failed for volume "d" : hostPath type check failed: /data is not a directory`)}
		p.Events[0].Count = count
		if f := only(t, p, evidence.FindingVolumeNotMounting); strings.Contains(f.Text, "failed attempts") != want {
			t.Errorf("count %d: %s", count, f.Text)
		}
	}
}

func TestNodePressureEvidence(t *testing.T) {
	node := &evidence.Node{Name: "n1", Unschedulable: true, Conditions: []evidence.Condition{{Type: "MemoryPressure", Status: "True"}}, Metrics: &evidence.NodeMetrics{Usage: map[string]string{"memory": "7900Mi"}}}
	p := evidence.NewPackage("node", "n1", evidenceTime)
	p.Node = node
	if f := only(t, p, evidence.FindingNodeUnderPressure); !hasCitation(f, evidence.EvidenceFile, "7900Mi") {
		t.Errorf("without the usage of the node: %+v", f.Evidence)
	}
	since := evidenceTime.Add(-10 * time.Minute)
	node.Conditions = []evidence.Condition{{Type: "Ready", Status: "False", Reason: "KubeletNotReady", Message: "container runtime is down", LastTransition: &since}}
	if f := only(t, p, evidence.FindingNodeNotReady); !strings.Contains(f.Text, "container runtime is down") || !strings.Contains(f.Text, "also cordoned") {
		t.Error(f.Text)
	}
}

func TestMissingReferences(t *testing.T) {
	// The kubelet joins the errors of the keys of one volume.
	got := missingRefs(`references non-existent keys: couldn't find key a in ConfigMap lab/x, couldn't find key b in Secret lab/y, couldn't find key a in ConfigMap lab/x`)
	if want := []missingRef{{"ConfigMap", "x", "a"}, {"Secret", "y", "b"}}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestLatestEventIsTheNewest(t *testing.T) {
	older, newer := evidenceTime.Add(-time.Hour), evidenceTime.Add(-time.Minute)
	first, last := warning("FailedScheduling", "0/1 nodes are available: 1 Insufficient cpu."), warning("FailedScheduling", "0/1 nodes are available: 1 Insufficient memory.")
	first.LastSeen, last.LastSeen = &older, &newer
	for _, events := range [][]evidence.Event{{first, last}, {last, first}} {
		p := pod(evidence.Container{Name: "a"})
		p.Pod.NodeName, p.Pod.Conditions, p.Events = "", nil, events
		if f := only(t, p, evidence.FindingPodUnschedulable); !strings.Contains(f.Text, "enough free memory") {
			t.Errorf("not the newest event: %s", f.Text)
		}
	}
}

// The Failed event of another problem does not hide the one that names what is missing.
func TestMissingReferenceOnlyInTheEvent(t *testing.T) {
	p := pod(evidence.Container{Name: "app", State: evidence.State{Type: "waiting", Reason: "CreateContainerConfigError"}})
	p.Events = []evidence.Event{warning("Failed", `Error: configmap "settings" not found`), warning("Failed", "Error: context deadline exceeded")}
	if f := only(t, p, evidence.FindingConfigMapOrSecretMissing); !strings.Contains(f.Text, "ConfigMap settings") {
		t.Error(f.Text)
	}
}

// Since when the pod has no sandbox, with and without the condition that says so.
func TestSandboxSince(t *testing.T) {
	ago := func(d time.Duration) *time.Time { at := evidenceTime.Add(-d); return &at }
	for _, c := range []struct {
		conditions []evidence.Condition
		waiting    string
		want       string // "" is no hypothesis: the sandbox exists
	}{
		{[]evidence.Condition{{Type: "PodReadyToStartContainers", Status: "False", LastTransition: ago(5 * time.Minute)}, {Type: "PodScheduled", Status: "True", LastTransition: ago(time.Hour)}}, "Other", "for 5 min,"},
		{[]evidence.Condition{{Type: "Initialized", Status: "True", LastTransition: ago(time.Hour)}, {Type: "PodScheduled", Status: "True", LastTransition: ago(10 * time.Minute)}}, "ContainerCreating", "for 10 min,"},
		{[]evidence.Condition{{Type: "PodScheduled", Status: "True", LastTransition: ago(10 * time.Minute)}}, "Other", ""},
	} {
		p := pod(evidence.Container{Name: "app", State: evidence.State{Type: "waiting", Reason: c.waiting}})
		p.Pod.Conditions = c.conditions
		p.Events = []evidence.Event{warning("FailedCreatePodSandBox", "Failed to create pod sandbox: rpc error: code = Unknown desc = no space left on device")}
		if c.want == "" {
			if fs := Run(p, en); len(fs) != 0 {
				t.Errorf("%v: %v", c.conditions, codes(fs))
			}
			continue
		}
		if f := only(t, p, evidence.FindingPodSandboxFailing); !strings.Contains(f.Text, c.want) {
			t.Errorf("want %q: %s", c.want, f.Text)
		}
	}
}

// A phrase built from parts can put a preposition that already has the article before
// another article, as in "pelo o volume", or leave it out.
func TestPortugueseContractions(t *testing.T) {
	twice := regexp.MustCompile(`(?i)(?:^|[^\p{L}])(?:(?:pel|d|n)[oa]s?|aos?|à|às) (?:[oa]s?|uma?) |(?:^|[^\p{L}])(?:por|em) [oa]s? `)
	for _, wrong := range []string{"espera pelo o volume", "pelo um volume", "do o pod", "em o nó"} {
		if !twice.MatchString(wrong + " x") {
			t.Fatalf("%q passes", wrong)
		}
	}
	check := func(name string, p *evidence.Package) {
		for _, f := range Run(p, i18n.New(i18n.Portuguese)) {
			if f.Code == evidence.FindingVolumeNotMounting && !strings.Contains(f.Text, "aguarda o volume ") && !strings.Contains(f.Text, "aguarda um volume ") {
				t.Errorf("%s: %s", name, f.Text)
			}
			for _, s := range append(f.NextSteps, f.Text) {
				if twice.MatchString(s) {
					t.Errorf("%s: %s", name, s)
				}
			}
		}
	}
	for _, name := range fixtures(t) {
		p, _ := load(t, name)
		check(name, p)
	}
	unnamed := pod(evidence.Container{Name: "app", State: evidence.State{Type: "waiting", Reason: "ContainerCreating"}})
	unnamed.Events = []evidence.Event{warning("FailedMount", "Unable to attach or mount volumes: timed out waiting for the condition")}
	if fs := Run(unnamed, en); len(fs) != 1 {
		t.Fatalf("hypotheses %v", codes(fs))
	}
	check("a volume without a name", unnamed)
}
