// Package chart tests the Helm chart by rendering it with the helm binary.
package chart

import (
	"bytes"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"sigs.k8s.io/yaml"
)

const root = "../.."

// render returns the objects of the chart as YAML documents, by kind.
func render(t *testing.T, args ...string) (map[string][][]byte, error) {
	t.Helper()
	helm, err := exec.LookPath("helm")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("helm missing in CI")
		}
		t.Skip("helm not installed")
	}
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(helm, append([]string{"template", "triagem", filepath.Join(root, "charts/triagem"), "--namespace", "tools"}, args...)...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, &renderError{stderr.String()}
	}
	return byKind(t, stdout.Bytes()), nil
}

type renderError struct{ text string }

func (e *renderError) Error() string { return e.text }

func byKind(t *testing.T, data []byte) map[string][][]byte {
	t.Helper()
	out := map[string][][]byte{}
	for _, doc := range strings.Split("\n"+string(data), "\n---") {
		var head struct{ Kind string }
		if err := yaml.Unmarshal([]byte(doc), &head); err != nil {
			t.Fatalf("%v\n%s", err, doc)
		}
		if head.Kind != "" {
			out[head.Kind] = append(out[head.Kind], []byte(doc))
		}
	}
	return out
}

func decode[T any](t *testing.T, docs [][]byte) []T {
	t.Helper()
	out := make([]T, len(docs))
	for i, d := range docs {
		if err := yaml.UnmarshalStrict(d, &out[i]); err != nil {
			t.Fatalf("%v\n%s", err, d)
		}
	}
	return out
}

// TestRBACEqualsManifests keeps the chart and deploy/rbac-*.yaml granting the same.
func TestRBACEqualsManifests(t *testing.T) {
	objs, err := render(t, "--set", "existingSecret=x,rbac.metrics=true")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]rbacv1.PolicyRule{}
	for _, r := range decode[rbacv1.ClusterRole](t, objs["ClusterRole"]) {
		got[r.Name[strings.LastIndex(r.Name, "-")+1:]] = r.Rules
	}
	if len(got) != 3 || len(objs["Role"]) != 0 || len(objs["RoleBinding"]) != 0 {
		t.Errorf("unexpected roles in the chart: %v", got)
	}
	for _, name := range []string{"read", "impersonate", "metrics"} {
		data, err := os.ReadFile(filepath.Join(root, "deploy", "rbac-"+name+".yaml"))
		if err != nil {
			t.Fatal(err)
		}
		want := decode[rbacv1.ClusterRole](t, byKind(t, data)["ClusterRole"])
		if len(want) != 1 || !reflect.DeepEqual(got[name], want[0].Rules) {
			t.Errorf("%s: the chart grants %+v, deploy/ grants %+v", name, got[name], want)
		}
	}

	// The ServiceAccount only gets the impersonation; reading belongs to the group.
	for _, b := range decode[rbacv1.ClusterRoleBinding](t, objs["ClusterRoleBinding"]) {
		want := rbacv1.Subject{Kind: "Group", APIGroup: rbacv1.GroupName, Name: "triagem:read"}
		if strings.HasSuffix(b.RoleRef.Name, "-impersonate") {
			want = rbacv1.Subject{Kind: "ServiceAccount", Namespace: "tools", Name: "triagem"}
		}
		if len(b.Subjects) != 1 || b.Subjects[0] != want || b.RoleRef.Name != b.Name {
			t.Errorf("binding %s: %+v to %+v, want %+v", b.Name, b.Subjects, b.RoleRef, want)
		}
	}
}

func TestDefaults(t *testing.T) {
	objs, err := render(t, "--set", "existingSecret=my-tokens")
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"Secret", "Ingress", "NetworkPolicy"} {
		if len(objs[kind]) > 0 {
			t.Errorf("the chart should not create %s by default", kind)
		}
	}
	if len(objs["ClusterRole"]) != 2 || len(objs["PersistentVolumeClaim"]) != 1 {
		t.Errorf("%d ClusterRoles and %d claims", len(objs["ClusterRole"]), len(objs["PersistentVolumeClaim"]))
	}
	d := decode[appsv1.Deployment](t, objs["Deployment"])[0]
	if *d.Spec.Replicas != 1 || d.Spec.Strategy.Type != appsv1.RecreateDeploymentStrategyType {
		t.Errorf("the queue is in memory and the volume has one writer: replicas %d, strategy %s", *d.Spec.Replicas, d.Spec.Strategy.Type)
	}
	if s := d.Spec.Template.Spec.Volumes[0].Secret; s == nil || s.SecretName != "my-tokens" {
		t.Errorf("tokens volume = %+v", d.Spec.Template.Spec.Volumes[0])
	}
}

// TestValueMissing covers helm upgrade --reuse-values, which keeps the values of the
// installed chart: one that is new in this chart does not exist, and an empty flag
// would not let the server start. null removes the value, with the same result.
func TestValueMissing(t *testing.T) {
	objs, err := render(t, "--set", "existingSecret=x,serve.maxSize=null")
	if err != nil {
		t.Fatal(err)
	}
	args := decode[appsv1.Deployment](t, objs["Deployment"])[0].Spec.Template.Spec.Containers[0].Args
	for _, a := range args {
		if strings.HasSuffix(a, "=") || strings.HasPrefix(a, "--max-size") {
			t.Errorf("argument %q in %v", a, args)
		}
	}
}

func TestValues(t *testing.T) {
	cases := []struct {
		name, set string
		wantErr   string
		kind      string // object that must contain want
		want      string
	}{
		{"no secret", "image.tag=x", "existingSecret is required", "", ""},
		{"network policy open to everyone", "existingSecret=x,networkPolicy.enabled=true", "networkPolicy.from is required", "", ""},
		{"tag", "existingSecret=x,image.tag=v1", "", "Deployment", "image: ghcr.io/pcechetto/triagem:v1\n"},
		{"digest wins", "existingSecret=x,image.tag=v1,image.digest=sha256:abc", "", "Deployment", "image: ghcr.io/pcechetto/triagem@sha256:abc\n"},
		{"cluster name", "existingSecret=x,clusterName=prod: shop", "", "Deployment", "- \"--cluster-name=prod: shop\"\n"},
		{"existing claim", "existingSecret=x,persistence.existingClaim=mine", "", "Deployment", "claimName: mine\n"},
		{"large number", "existingSecret=x,serve.keep=2000000", "", "Deployment", "--keep=2000000\n"},
		{"no volume", "existingSecret=x,persistence.enabled=false", "", "Deployment", "emptyDir:"},
		{"size limit", "existingSecret=x,serve.maxSize=800Mi", "", "Deployment", "- --max-size=800Mi\n"},
		{"only Linux nodes", "existingSecret=x,nodeSelector.pool=ops", "", "Deployment", "nodeSelector:\n        kubernetes.io/os: linux\n        pool: ops\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			objs, err := render(t, "--set", c.set)
			if c.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), c.wantErr) {
					t.Fatalf("error = %v, want %q", err, c.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !slices.ContainsFunc(objs[c.kind], func(d []byte) bool { return strings.Contains(string(d), c.want) }) {
				t.Errorf("%s without %q:\n%s", c.kind, c.want, objs[c.kind])
			}
		})
	}
}

// Kubernetes waits for the shortest of the tolerations that match a taint, so one of the
// user for a lost node replaces the one of nodeLostSeconds.
func TestTolerations(t *testing.T) {
	const key = "tolerations[0].key=node.kubernetes.io/unreachable,tolerations[0].operator=Exists,"
	for name, c := range map[string]struct {
		set  string
		want map[string]int64 // seconds by key
	}{
		"default":           {"nodeLostSeconds=30", map[string]int64{"not-ready": 30, "unreachable": 30}},
		"of the user":       {key + "tolerations[0].effect=NoExecute,tolerations[0].tolerationSeconds=600", map[string]int64{"not-ready": 30, "unreachable": 600}},
		"any effect":        {key + "tolerations[0].tolerationSeconds=600", map[string]int64{"not-ready": 30, "unreachable": 600}},
		"only to schedule":  {key + "tolerations[0].effect=NoSchedule", map[string]int64{"not-ready": 30, "unreachable": 30}},
		"of something else": {"tolerations[0].key=pool,tolerations[0].operator=Exists", map[string]int64{"not-ready": 30, "unreachable": 30}},
	} {
		t.Run(name, func(t *testing.T) {
			objs, err := render(t, "--set", "existingSecret=x,"+c.set)
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]int64{}
			for _, tl := range decode[appsv1.Deployment](t, objs["Deployment"])[0].Spec.Template.Spec.Tolerations {
				k, ok := strings.CutPrefix(tl.Key, "node.kubernetes.io/")
				if !ok || tl.TolerationSeconds == nil {
					continue
				}
				if s, seen := got[k]; !seen || *tl.TolerationSeconds < s {
					got[k] = *tl.TolerationSeconds
				}
			}
			if !maps.Equal(got, c.want) {
				t.Errorf("seconds %v, want %v", got, c.want)
			}
		})
	}
}
