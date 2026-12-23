// Package ekslab runs hack/eks-lab.sh with simulated aws, terraform, kubectl, helm and
// curl: a mistake in that script leaves resources that cost money in an AWS account.
package ekslab

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"testing"
)

const root = "../.."

// rule is the answer to the calls that match it. The first one that matches answers.
type rule struct {
	Match string // regular expression, on the call as it is logged
	Out   string
	Err   string // also makes the call fail
	Times int    // answers only the first calls; 0 is all of them
	Kill  bool   // ends the script at this call, like a closed terminal
}

// healthy is a lab that is on, and that ends without leaving anything.
var healthy = []rule{
	{Match: `^curl .*checkip`, Out: "203.0.113.7\n"},
	{Match: `^openssl rand`, Out: "0123456789abcdef\n"},
	{Match: `^sleep `},
	{Match: `^terraform (init|plan|apply|destroy) `},
	{Match: `^terraform state list`, Out: "module.eks.aws_eks_cluster.this[0]\nmodule.vpc.aws_vpc.this[0]\n"},
	{Match: `^terraform output -raw user_name`, Out: "triagem-lab-person"},
	{Match: `^terraform output -raw registry`, Out: "111122223333.dkr.ecr.us-east-2.amazonaws.com"},
	{Match: `^terraform output -raw karpenter_queue`, Out: "triagem-lab-queue"},
	{Match: `^terraform output -json role_arns`, Out: `{"analyst":"arn:aws:iam::111122223333:role/analyst","view":"arn:aws:iam::111122223333:role/view"}`},
	{Match: `^aws sts get-caller-identity --query Account --output text$`, Out: "111122223333\n"},
	{Match: `^aws ec2 describe-instance-types --instance-types m7i-flex.large --query InstanceTypes`, Out: "2\n"},
	{Match: `^aws service-quotas get-service-quota --service-code ec2 --quota-code L-1216C47A `, Out: "16.0\n"},
	{Match: `^aws eks describe-cluster`, Out: "ACTIVE\n"},
	{Match: `^aws eks update-kubeconfig`},
	{Match: `^aws iam create-access-key`, Out: `{"AccessKeyId":"KEYID","SecretAccessKey":"KEYSECRET"}`},
	{Match: `^aws \S+ (list|describe)-.* --output text$`},
	{Match: `^kubectl get crd nodepools.karpenter.sh --ignore-not-found -o name$`},
	{Match: `^kubectl get nodes -o json`, Out: `{"items":[{"metadata":{"name":"n1"},"status":{"conditions":[{"type":"Ready","status":"True"}]}}]}`},
	{Match: `^kubectl get services -A`, Out: `{"items":[{"metadata":{"namespace":"default","name":"kubernetes"},"spec":{"type":"ClusterIP"}}]}`},
	{Match: `^kubectl get pv -o json`, Out: `{"items":[]}`},
	{Match: `^kubectl -n triagem get secret`, Err: "not found"},
	{Match: `^kubectl create -o name`, Out: "pod/stop-kubelet-x\n"},
	{Match: `^kubectl config view`, Out: "user-of-the-role"},
	{Match: `^kubectl (get --raw|wait|apply|delete|taint|label|create|config|-n) ?`},
	{Match: `^helm upgrade --install `},
}

// TestMain: called by the name of one of the programs, the test binary is that program.
func TestMain(m *testing.M) {
	if name := filepath.Base(os.Args[0]); os.Getenv("EKSLAB_TEST") != "" && !strings.HasPrefix(name, "ekslab") {
		os.Exit(simulate(name, os.Args[1:]))
	}
	os.Exit(m.Run())
}

// simulate logs the call and answers it. It refuses what could reach something that is
// not the lab: the current kubeconfig or the current AWS profile.
func simulate(name string, args []string) int {
	fail := func(format string, a ...any) int {
		fmt.Fprintf(os.Stderr, format+"\n", a...)
		return 97
	}
	take := func(flag string) string { // removes the flag from the logged call
		i := slices.Index(args, flag)
		if i < 0 || i+1 >= len(args) {
			return ""
		}
		value := args[i+1]
		args = slices.Delete(slices.Clone(args), i, i+2)
		return value
	}
	dir, home := os.Getenv("EKSLAB_TEST"), os.Getenv("DIR")
	written, content := "", "written by "+name // file that the program writes when it works
	switch name {
	case "kubectl", "helm":
		if k := take("--kubeconfig"); !strings.HasPrefix(k, home+"/") {
			return fail("NOT THE LAB: %s with the kubeconfig %q", name, k)
		}
	case "aws":
		if p := take("--profile"); !strings.HasPrefix(p, "triagem-lab") {
			return fail("NOT THE LAB: aws with the profile %q", p)
		}
		region := take("--region") // without it, the region of the shell or of the profile
		if want := os.Getenv("EKSLAB_REGION"); region != want {
			return fail("NOT THE LAB: aws in the region %q, not in %q", region, want)
		}
		args = slices.DeleteFunc(args, func(a string) bool { return a == "--no-cli-pager" })
		if slices.Contains(args, "update-kubeconfig") {
			written = args[slices.Index(args, "--kubeconfig")+1]
		}
	case "terraform":
		if p := os.Getenv("AWS_PROFILE"); p != "" {
			return fail("NOT THE LAB: terraform with AWS_PROFILE=%q", p)
		}
		args = args[1:] // -chdir
		if args[0] == "plan" {
			out, _ := strings.CutPrefix(args[slices.IndexFunc(args, func(a string) bool { return strings.HasPrefix(a, "-out=") })], "-out=")
			written = filepath.Join(dir, "hack/eks", out)
			region, _ := strings.CutPrefix(args[slices.IndexFunc(args, func(a string) bool { return strings.HasPrefix(a, "region=") })], "region=")
			content = fmt.Sprintf(`{"variables":{"region":{"value":%q},"karpenter":{"value":%t}},"resource_changes":[%s]}`,
				region, slices.Contains(args, "karpenter=true"), os.Getenv("EKSLAB_NODES"))
		}
	}
	call := strings.TrimSpace(name + " " + strings.Join(args, " "))
	if name == "kubectl" && slices.Contains(args, "service") {
		_, _ = io.Copy(io.Discard, os.Stdin) // takes the rest of a loop that reads from stdin
	}
	if slices.Contains(args, "-") {
		stdin, _ := io.ReadAll(os.Stdin)
		call += "\n" + string(stdin)
	}
	log, err := os.OpenFile(filepath.Join(dir, "calls"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return fail("%v", err)
	}
	if _, err := log.WriteString(call + "\x00"); err != nil {
		return fail("%v", err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "rules"))
	var rules []rule
	if err := json.Unmarshal(data, &rules); err != nil {
		return fail("%v", err)
	}
	for i, r := range rules {
		if !regexp.MustCompile(r.Match).MatchString(call) {
			continue
		}
		if r.Times > 0 {
			used := filepath.Join(dir, fmt.Sprintf("used-%d", i))
			n, _ := os.ReadFile(used)
			if len(n) >= r.Times {
				continue
			}
			_ = os.WriteFile(used, append(n, '.'), 0o600)
		}
		if r.Kill {
			_ = syscall.Kill(0, syscall.SIGKILL) // the script and its programs: see Setpgid
		}
		fmt.Print(r.Out)
		if r.Err != "" {
			fmt.Fprintln(os.Stderr, r.Err)
			return 254
		}
		if written != "" {
			if err := os.WriteFile(written, []byte(content), 0o666); err != nil {
				return fail("%v", err)
			}
		}
		return 0
	}
	if plan, ok := strings.CutPrefix(call, "terraform show -json "); ok {
		saved, err := os.ReadFile(filepath.Join(dir, "hack/eks", plan))
		if err != nil {
			return fail("%v", err)
		}
		fmt.Print(string(saved))
		return 0
	}
	return fail("UNEXPECTED CALL: %s", call)
}

// lab is a copy of the script and its files, with the simulated programs first in PATH.
type lab struct {
	t         *testing.T
	root, dir string
	rules     []rule // before the ones of healthy
	env       []string
}

func newLab(t *testing.T, rules ...rule) *lab {
	t.Helper()
	for _, tool := range []string{"bash", "jq"} {
		if _, err := exec.LookPath(tool); err != nil {
			if os.Getenv("CI") != "" {
				t.Fatalf("%s missing in CI", tool)
			}
			t.Skipf("%s not installed", tool)
		}
	}
	l := &lab{t: t, root: t.TempDir(), rules: rules}
	l.dir = filepath.Join(l.root, "kube")
	for _, f := range []string{"hack/eks-lab.sh", "hack/alertmanager.yaml", "hack/eks/karpenter.yaml", "scenarios/00-namespace.yaml"} {
		data, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			t.Fatal(err)
		}
		l.write(f, string(data))
	}
	l.write("hack/eks/terraform.tfvars", `account_id = "111122223333"`)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(l.root, "bin"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"aws", "terraform", "kubectl", "helm", "curl", "openssl", "sleep"} {
		if err := os.Symlink(exe, filepath.Join(l.root, "bin", name)); err != nil {
			t.Fatal(err)
		}
	}
	return l
}

// on puts the lab in the state after "up": resources in the state of Terraform and the
// kubeconfig of who created it.
func (l *lab) on() *lab {
	l.write("hack/eks/terraform.tfstate", `{"resources":[
	  {"instances":[{"attributes":{"arn":"arn:aws:iam::111122223333:role/x"}}]},
	  {"instances":[{"attributes":{"arn":"arn:aws:eks:us-east-2:111122223333:cluster/triagem-lab"}}]},
	  {"instances":[{"attributes":{"id":"without-arn"}}]}]}`)
	l.write("kube/admin.config", "x")
	return l
}

func (l *lab) write(path, content string) {
	l.t.Helper()
	path = filepath.Join(l.root, path)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		l.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		l.t.Fatal(err)
	}
}

// read returns the content of a file of the lab, or "" when it does not exist.
func (l *lab) read(path string) string {
	data, _ := os.ReadFile(filepath.Join(l.root, path))
	return string(data)
}

type result struct {
	t     *testing.T
	calls []string
	out   string // stdout and stderr
	ok    bool
}

func (l *lab) run(args ...string) result {
	l.t.Helper()
	for _, old := range []string{"calls", "rules"} {
		_ = os.Remove(filepath.Join(l.root, old))
	}
	data, _ := json.Marshal(slices.Concat(l.rules, healthy))
	l.write("rules", string(data))
	cmd := exec.Command("bash", append([]string{filepath.Join(l.root, "hack/eks-lab.sh")}, args...)...)
	cmd.Dir = l.root
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Env = append(os.Environ(), "PATH="+filepath.Join(l.root, "bin")+":"+os.Getenv("PATH"), "EKSLAB_TEST="+l.root, "DIR="+l.dir,
		"AWS_PROFILE=company", "AWS_REGION=eu-west-1", "AWS_DEFAULT_REGION=eu-west-1", "KUBECONFIG=/company/config", "EKSLAB_REGION=us-east-2", "EKSLAB_NODES="+nodes(2, 1), "REGION=", "SKIP_CLEANUP=", "AUTO_APPROVE=", "AWS_PROFILE_NAME=")
	cmd.Env = append(cmd.Env, l.env...)
	out, err := cmd.CombinedOutput()
	r := result{t: l.t, out: string(out), ok: err == nil}
	if calls := strings.TrimSuffix(l.read("calls"), "\x00"); calls != "" {
		r.calls = strings.Split(calls, "\x00")
	}
	for _, bad := range []string{"NOT THE LAB", "UNEXPECTED CALL", "unbound variable", "command not found"} {
		if strings.Contains(r.out, bad) {
			l.t.Fatalf("%v:\n%s", args, r.out)
		}
	}
	return r
}

// want checks how the script ended, and what it said.
func (r result) want(ok bool, says ...string) {
	r.t.Helper()
	if r.ok != ok {
		r.t.Errorf("worked = %t, want %t", r.ok, ok)
	}
	for _, s := range says {
		if !strings.Contains(r.out, s) {
			r.t.Errorf("the output does not say %q", s)
		}
	}
	if r.t.Failed() {
		r.t.Fatalf("output:\n%s\ncalls:\n%s", r.out, strings.Join(r.calls, "\n"))
	}
}

// inOrder checks that these calls happened, one after the other.
func (r result) inOrder(calls ...string) {
	r.t.Helper()
	next := 0
	for _, c := range r.calls {
		if next < len(calls) && strings.HasPrefix(c, calls[next]) {
			next++
		}
	}
	if next < len(calls) {
		r.t.Fatalf("no %q (call %d of the order), calls:\n%s", calls[next], next+1, strings.Join(r.calls, "\n"))
	}
}

func (r result) never(calls ...string) {
	r.t.Helper()
	for _, c := range r.calls {
		for _, no := range calls {
			if strings.HasPrefix(c, no) {
				r.t.Fatalf("should not call %q:\n%s", no, strings.Join(r.calls, "\n"))
			}
		}
	}
}

func (l *lab) mode(path string, want os.FileMode) {
	l.t.Helper()
	info, err := os.Stat(filepath.Join(l.root, path))
	if err != nil {
		l.t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != want {
		l.t.Errorf("%s has mode %o, want %o", path, got, want)
	}
}

func TestPlan(t *testing.T) {
	l := newLab(t)
	r := l.run("plan", "-var", "karpenter=true")
	r.want(true)
	r.inOrder("terraform init", "terraform plan -input=false -var aws_profile=triagem-lab -var region=us-east-2 -var allowed_cidr=203.0.113.7/32 -out=unchecked.tfplan -var karpenter=true")
	r.never("kubectl", "terraform apply", "terraform destroy")

	l = newLab(t, rule{Match: "^aws sts", Out: "999999999999\n"})
	r = l.run("plan")
	r.want(false, "is in the account 999999999999")
	r.never("terraform")

	l = newLab(t, rule{Match: "^curl", Err: "no internet"})
	r = l.run("plan")
	r.want(false)
	r.never("terraform")

	l = newLab(t)
	_ = os.Remove(filepath.Join(l.root, "hack/eks/terraform.tfvars"))
	r = l.run("plan")
	r.want(false, "terraform.tfvars.example")
	r.never("terraform")
}

// nodes is the part of a plan with one node group for each number, as Terraform writes it.
func nodes(counts ...int) string {
	groups := []string{`{"type":"aws_vpc","change":{"after":{"cidr_block":"10.0.0.0/16"}}}`, `{"type":"aws_eks_node_group","change":{"after":null}}`} // the last one is being deleted
	for _, n := range counts {
		groups = append(groups, fmt.Sprintf(`{"type":"aws_eks_node_group","change":{"after":{"instance_types":["m7i-flex.large"],"scaling_config":[{"desired_size":1,"max_size":%d,"min_size":1}]}}}`, n))
	}
	return strings.Join(groups, ",")
}

// Over the quota no node starts, and the cluster costs anyway: then there is no plan to apply.
func TestQuota(t *testing.T) {
	quota := func(answer string) rule { return rule{Match: "^aws service-quotas get-service-quota", Out: answer} }
	for _, c := range []struct {
		name  string
		rules []rule
		nodes string
		args  []string
		ok    bool
		says  string
	}{
		{"exactly enough", []rule{quota("6.0\n")}, nodes(2, 1), nil, true, "needs 6 vCPUs, and the account can use 6"},
		{"one less", []rule{quota("5.0\n")}, nodes(2, 1), nil, false, "needs 6 vCPUs, and this account can use 5 at a time in us-east-2"},
		{"the small subnet", []rule{quota("7.0\n")}, nodes(2, 1, 1), nil, false, "needs 8 vCPUs"},
		{"Karpenter", []rule{quota("9.0\n")}, nodes(2, 1), []string{"-var", "karpenter=true"}, false, "needs 10 vCPUs"},
		{"every part", []rule{quota("12.0\n")}, nodes(2, 1, 1), []string{"-var", "karpenter=true"}, true, "needs 12 vCPUs"},
		{"a larger machine", []rule{quota("8.0\n"), {Match: "^aws ec2 describe-instance-types", Out: "4\n"}}, nodes(2, 1), nil, false, "needs 12 vCPUs"},
		{"a warning of the CLI", []rule{quota("a warning\n16.0\n")}, nodes(2, 1), nil, true, "can use 16"},
		{"the default quota", []rule{{Match: "^aws service-quotas get-service-quota", Err: "An error occurred (NoSuchResourceException)"},
			{Match: "^aws service-quotas get-aws-default-service-quota --service-code ec2 --quota-code L-1216C47A ", Out: "5.0\n"}}, nodes(2, 1), nil, false, "can use 5"},
		{"no answer about the quota", []rule{{Match: "^aws service-quotas get-service-quota", Err: "AccessDeniedException"},
			{Match: "^aws service-quotas get-aws-default-service-quota", Out: "16.0\n"}}, nodes(2, 1), nil, false, "AccessDeniedException"},
		{"a quota that is not a number", []rule{quota("None\n")}, nodes(2, 1), nil, false, "Cannot tell the vCPU quota of the account: None"},
		{"no answer about the machine", []rule{{Match: "^aws ec2 describe-instance-types", Err: "InvalidInstanceType"}}, nodes(2, 1), nil, false, "InvalidInstanceType"},
		{"a machine that is not a number", []rule{{Match: "^aws ec2 describe-instance-types", Out: "None\n"}}, nodes(2, 1), nil, false, "Cannot tell the vCPUs of m7i-flex.large"},
		{"a plan without nodes", nil, nodes(), nil, false, "The plan has no node"},
		{"a plan that cannot be read", []rule{{Match: "^terraform show", Err: "show failed", Times: 1}}, nodes(2, 1), nil, false, "Cannot read the plan"},
		{"interrupted before the quota", []rule{{Match: "^aws service-quotas", Kill: true}}, nodes(2, 1), nil, false, ""},
		{"interrupted before the machine", []rule{{Match: "^aws ec2 describe-instance-types", Kill: true}}, nodes(2, 1), nil, false, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			l := newLab(t, c.rules...)
			l.env = []string{"EKSLAB_NODES=" + c.nodes}
			l.write("hack/eks/lab.tfplan", `{"variables":{"region":{"value":"us-east-2"}}}`) // of an older plan
			l.run(append([]string{"plan"}, c.args...)...).want(c.ok, c.says)
			up := l.run("up")
			if up.ok != c.ok {
				t.Errorf("after it, up worked = %t\n%s", up.ok, up.out)
			}
			if !c.ok {
				up.want(false, "plan first")
				up.never("terraform apply")
			}
		})
	}
}

func TestUp(t *testing.T) {
	l := newLab(t)
	r := l.run("up")
	r.want(false, "plan first")
	r.never("terraform")

	l.run("plan").want(true)
	r = l.run("up")
	r.want(true, "costs money until")
	r.inOrder("terraform apply -input=false lab.tfplan", "aws eks update-kubeconfig --name triagem-lab", "kubectl wait --for=condition=Ready nodes", "kubectl apply")
	if l.read("hack/eks/lab.tfplan") != "" {
		t.Error("a plan that was applied stays")
	}
	l.mode("kube", 0o700)
	l.mode("kube/admin.config", 0o600)

	// The plan is for another region: applied here, no other command would find the lab.
	l = newLab(t)
	l.env = []string{"REGION=sa-east-1", "EKSLAB_REGION=sa-east-1"}
	l.run("plan").want(true)
	l.env = nil
	r = l.run("up")
	r.want(false, "the plan is for sa-east-1, not for us-east-2", "REGION=sa-east-1")
	r.never("terraform apply", "aws", "kubectl")
	l.env = []string{"REGION=sa-east-1", "EKSLAB_REGION=sa-east-1"}
	l.run("up").want(true)

	l = newLab(t, rule{Match: "^terraform apply", Err: "InvalidParameterCombination: not eligible for Free Tier"})
	l.run("plan").want(true)
	r = l.run("up")
	r.want(false, "Free Tier")
	r.never("aws", "kubectl")
}

func TestAccessKey(t *testing.T) {
	refused := rule{Match: "^aws iam create-access-key", Err: "AccessDenied", Times: 1}
	l := newLab(t, refused).on()
	l.run("access-key").want(false, "AccessDenied")
	if _, err := os.Stat(filepath.Join(l.dir, "aws-credentials")); err == nil {
		t.Fatal("AWS gave no key, and there is a file for it")
	}

	// AWS takes some seconds to accept the new key.
	l.rules = []rule{{Match: "^aws eks update-kubeconfig", Err: "InvalidClientTokenId", Times: 3}}
	r := l.run("access-key")
	r.want(true)
	r.inOrder("aws iam create-access-key --user-name triagem-lab-person", "sleep", "kubectl config set-credentials user-of-the-role", "kubectl apply")
	if got := l.read("kube/aws-credentials"); got != "[triagem-lab-person]\naws_access_key_id = KEYID\naws_secret_access_key = KEYSECRET\n" {
		t.Errorf("credentials:\n%s", got)
	}
	if got := l.read("kube/aws-config"); !strings.Contains(got, "[profile triagem-lab-view]\nrole_arn = arn:aws:iam::111122223333:role/view\nsource_profile = triagem-lab-person\n") {
		t.Errorf("config:\n%s", got)
	}
	for _, f := range []string{"aws-credentials", "aws-config", "analyst.config", "view.config"} {
		l.mode("kube/"+f, 0o600)
	}
	if strings.Contains(r.out+strings.Join(r.calls, ""), "KEYSECRET") {
		t.Error("the secret appears in the output or in the arguments of a program")
	}

	// A role that never answers. After it, the command goes on with the same key.
	keys := rule{Match: "^aws iam list-access-keys --user-name triagem-lab-person ", Out: "OTHER\tKEYID\n"}
	l.rules = []rule{keys, {Match: "^aws eks update-kubeconfig", Err: "AccessDenied: sts:AssumeRole"}}
	r = l.run("access-key")
	r.want(false, "sts:AssumeRole")
	r.never("aws iam create-access-key")
	l.rules = []rule{keys}
	r = l.run("access-key")
	r.want(true)
	r.never("aws iam create-access-key")

	// AWS does not answer: the key may be good, and its secret is only here.
	l.rules = []rule{{Match: "^aws iam list-access-keys", Err: "Throttling"}}
	r = l.run("access-key")
	r.want(false, "Throttling")
	r.never("aws iam create-access-key")
	if !strings.Contains(l.read("kube/aws-credentials"), "KEYSECRET") {
		t.Error("the key was deleted without knowing whether AWS still has it")
	}

	// The user of another session was deleted, and its key with it.
	for _, known := range []string{"", "None\n", "KEYID2\tOTHER\n"} {
		l.write("kube/aws-credentials", "[triagem-lab-person]\naws_access_key_id = KEYID\naws_secret_access_key = OLD\n")
		l.rules = []rule{{Match: "^aws iam list-access-keys", Out: known}}
		r = l.run("access-key")
		r.want(true, "AWS does not have the key")
		r.inOrder("aws iam list-access-keys", "aws iam create-access-key", "aws eks update-kubeconfig")
		if got := l.read("kube/aws-credentials"); !strings.Contains(got, "KEYSECRET") || strings.Contains(got, "OLD") {
			t.Errorf("credentials:\n%s", got)
		}
	}

	// Without the folder, AWS would create a key whose secret nobody keeps.
	l = newLab(t).on()
	_ = os.RemoveAll(l.dir)
	l.run("access-key").want(true)
	l.mode("kube", 0o700)
	l.mode("kube/aws-credentials", 0o600)
	l = newLab(t).on()
	_ = os.RemoveAll(l.dir)
	l.write("kube", "a file")
	r = l.run("access-key")
	r.want(false)
	r.never("aws iam create-access-key")
}

func TestApply(t *testing.T) {
	l := newLab(t).on()
	l.write("with.yaml", "image: REGISTRY/triagem-lab/app:1\n")
	l.write("without.yaml", "image: busybox:1.36\n")
	r := l.run("apply", "with.yaml")
	r.want(true)
	r.inOrder("kubectl apply -f -\nimage: 111122223333.dkr.ecr.us-east-2.amazonaws.com/triagem-lab/app:1\n")
	r = l.run("apply", "without.yaml")
	r.want(true)
	r.inOrder("kubectl apply -f -\nimage: busybox:1.36\n")
	r.never("terraform")
	l.run("apply").want(false)
	l.run("apply", "none.yaml").want(false)
}

func TestStopKubelet(t *testing.T) {
	l := newLab(t).on()
	r := l.run("stop-kubelet", "n1", "5")
	r.want(true, "starts again in 5 minutes")
	r.inOrder("kubectl create -o name -f -", "kubectl wait --for=condition=Ready=Unknown node/n1")
	for _, want := range []string{"nodeName: n1\n", "systemd-run --on-active=5min systemctl start kubelet && systemctl stop kubelet"} {
		if !strings.Contains(r.calls[0], want) {
			t.Errorf("the pod does not have %q:\n%s", want, r.calls[0])
		}
	}
	for _, args := range [][]string{{"stop-kubelet"}, {"stop-kubelet", "n1", "5; reboot"}} {
		r := l.run(args...)
		r.want(false)
		r.never("kubectl")
	}
}

func TestInstallers(t *testing.T) {
	l := newLab(t).on()
	r := l.run("webhook", "v0.11.0", "--set", "persistence.storageClass=gp3")
	r.want(true)
	r.inOrder("kubectl label namespace triagem pod-security.kubernetes.io/enforce=restricted", "kubectl -n triagem create secret generic triagem-tokens",
		"helm upgrade --install triagem oci://ghcr.io/pcechetto/charts/triagem --version 0.11.0 --namespace triagem --set existingSecret=triagem-tokens,clusterName=triagem-lab --set persistence.storageClass=gp3", "kubectl apply")
	l.rules = []rule{{Match: "^kubectl -n triagem get secret"}}
	r = l.run("webhook", "0.11.0")
	r.want(true)
	r.never("kubectl -n triagem create secret")
	l.run("webhook").want(false, "version of the chart")

	l = newLab(t).on()
	r = l.run("karpenter")
	r.want(true)
	r.inOrder("helm upgrade --install karpenter", "kubectl apply", "kubectl wait --for=condition=Ready nodepool/triagem-lab")
	l.rules = []rule{{Match: "^terraform output -raw karpenter_queue"}}
	r = l.run("karpenter")
	r.want(false, "karpenter=true")
	r.never("helm")

	l = newLab(t).on()
	r = l.run("rancher")
	r.want(true)
	r.inOrder("helm upgrade --install cert-manager", "helm upgrade --install rancher")
	l.mode("kube/rancher.password", 0o600)
	r = l.run("rancher") // the password of the first installation is the one that works
	r.want(true)
	r.never("openssl")
	if strings.Contains(r.out+strings.Join(r.calls, ""), "0123456789abcdef") {
		t.Error("the password appears in the output or in the arguments of a program")
	}
}

func TestDown(t *testing.T) {
	const destroy = "terraform destroy -var aws_profile=triagem-lab -var region=us-east-2 -var allowed_cidr="
	const lastCheck = "aws iam list-users"
	notFound := "An error occurred (ResourceNotFoundException) when calling the DescribeCluster operation: No cluster found for name: triagem-lab."

	t.Run("a lab that is on", func(t *testing.T) {
		l := newLab(t).on()
		l.write("kube/aws-credentials", "x")
		r := l.run("down")
		r.want(true, "Nothing left in us-east-2")
		r.inOrder("kubectl get --raw /readyz", "kubectl delete namespace triagem-lab triagem", "kubectl get pv", destroy, lastCheck)
		r.never("kubectl taint", "kubectl delete nodepools", "aws eks update-kubeconfig")
		if strings.Contains(strings.Join(r.calls, "\n"), "-auto-approve") {
			t.Error("Terraform deletes without asking")
		}
		if _, err := os.Stat(l.dir); err == nil {
			t.Error("the folder of the credentials stays")
		}
	})
	t.Run("nothing was created", func(t *testing.T) {
		r := newLab(t).run("down")
		r.want(true, "Nothing left")
		r.inOrder(lastCheck)
		r.never("terraform", "kubectl")
	})
	t.Run("up stopped before the cluster", func(t *testing.T) {
		l := newLab(t, rule{Match: "^aws eks describe-cluster", Err: notFound}).on()
		_ = os.RemoveAll(l.dir)
		r := l.run("down")
		r.want(true)
		r.inOrder(destroy, lastCheck)
		r.never("kubectl")
	})
	t.Run("up stopped after the cluster", func(t *testing.T) {
		l := newLab(t).on()
		_ = os.RemoveAll(l.dir)
		r := l.run("down")
		r.want(true)
		r.inOrder("aws eks update-kubeconfig", "kubectl get --raw /readyz", "kubectl delete namespace", destroy, lastCheck)
	})
	for _, status := range []string{"CREATING", "FAILED", "DELETING"} {
		t.Run("the cluster is "+status, func(t *testing.T) { // AWS gives no kubeconfig of it
			l := newLab(t, rule{Match: "^aws eks describe-cluster", Out: status + "\n"}, rule{Match: "^aws eks update-kubeconfig", Err: "Cluster status is " + status}).on()
			_ = os.RemoveAll(l.dir)
			r := l.run("down")
			r.want(true, "The cluster is "+status, "Nothing left")
			r.inOrder("aws eks describe-cluster", destroy, lastCheck)
			r.never("kubectl")
		})
	}
	t.Run("the cluster is UPDATING", func(t *testing.T) {
		r := newLab(t, rule{Match: "^aws eks describe-cluster", Out: "UPDATING\n"}).on().run("down")
		r.want(true)
		r.inOrder("kubectl delete namespace", destroy)
	})
	t.Run("a status that the script does not know", func(t *testing.T) {
		r := newLab(t, rule{Match: "^aws eks describe-cluster", Out: "SLEEPING\n"}).on().run("down")
		r.want(false, "SLEEPING")
		r.never("terraform destroy", "kubectl")
	})
	t.Run("AWS does not answer", func(t *testing.T) {
		l := newLab(t, rule{Match: "^aws eks describe-cluster", Err: "ExpiredTokenException"}).on()
		r := l.run("down")
		r.want(false, "cannot tell whether the cluster exists: ExpiredTokenException")
		r.never("terraform destroy", "kubectl")
		if l.read("kube/admin.config") == "" {
			t.Error("the kubeconfig was deleted, and the lab is still on")
		}
	})
	t.Run("the API server does not answer", func(t *testing.T) {
		l := newLab(t, rule{Match: "^kubectl get --raw /readyz", Err: "i/o timeout"}).on()
		r := l.run("down")
		r.want(false, "SKIP_CLEANUP=1", "run plan")
		r.never("terraform destroy", "kubectl delete")
		l.env = []string{"SKIP_CLEANUP=1", "AUTO_APPROVE=1"}
		r = l.run("down")
		r.want(true)
		r.inOrder(destroy+"203.0.113.7/32 -auto-approve", lastCheck)
		r.never("kubectl", "aws eks describe-cluster")
	})
	t.Run("a volume that stays", func(t *testing.T) {
		volume := `{"items":[{"metadata":{"name":"pvc-1"},"spec":{"claimRef":{"namespace":"other","name":"data"}}}]}`
		l := newLab(t, rule{Match: "^kubectl get pv", Out: volume}).on()
		r := l.run("down")
		r.want(false, "pvc-1 other/data", "SKIP_CLEANUP=1")
		r.never("terraform destroy")
		l.rules[0].Times = 2 // the driver takes a while to delete it
		r = l.run("down")
		r.want(true)
		r.inOrder("kubectl get pv", "sleep", "kubectl get pv", "sleep", "kubectl get pv", destroy)
	})
	t.Run("what the cluster created in AWS", func(t *testing.T) {
		l := newLab(t,
			rule{Match: "^kubectl get crd nodepools", Out: "customresourcedefinition.apiextensions.k8s.io/nodepools.karpenter.sh\n"},
			rule{Match: "^kubectl get services -A", Out: `{"items":[{"metadata":{"namespace":"a","name":"web"},"spec":{"type":"LoadBalancer"}},{"metadata":{"namespace":"b","name":"in"},"spec":{"type":"ClusterIP"}},{"metadata":{"namespace":"c","name":"api"},"spec":{"type":"LoadBalancer"}}]}`},
			rule{Match: "^kubectl get nodes -o json", Out: `{"items":[{"metadata":{"name":"n1"},"status":{"conditions":[{"type":"Ready","status":"True"}]}},{"metadata":{"name":"lost"},"status":{"conditions":[{"type":"MemoryPressure","status":"Unknown"},{"type":"Ready","status":"Unknown"}]}}]}`},
		).on()
		r := l.run("down")
		r.want(true)
		r.inOrder("kubectl delete nodepools.karpenter.sh --all", "kubectl wait --for=delete nodeclaims.karpenter.sh", "kubectl taint node lost node.kubernetes.io/out-of-service=lab-deleted:NoExecute",
			"kubectl -n a delete service web", "kubectl -n c delete service api", "kubectl delete namespace", destroy)
		r.never("kubectl taint node n1", "kubectl -n b")
	})
	for _, step := range []string{"^kubectl get crd nodepools", "^kubectl delete nodepools", "^kubectl wait --for=delete nodeclaims", "^kubectl get nodes", "^kubectl taint", "^kubectl get services", "^kubectl -n a delete service", "^kubectl delete namespace", "^kubectl get pv"} {
		t.Run("stops when this fails: "+step, func(t *testing.T) {
			l := newLab(t, rule{Match: step, Err: "timed out"},
				rule{Match: "^kubectl get crd nodepools", Out: "customresourcedefinition.apiextensions.k8s.io/nodepools.karpenter.sh\n"},
				rule{Match: "^kubectl get services -A", Out: `{"items":[{"metadata":{"namespace":"a","name":"web"},"spec":{"type":"LoadBalancer"}}]}`},
				rule{Match: "^kubectl get nodes -o json", Out: `{"items":[{"metadata":{"name":"lost"},"status":{"conditions":[{"type":"Ready","status":"False"}]}}]}`},
			).on()
			r := l.run("down")
			r.want(false, "timed out")
			r.never("terraform destroy")
		})
	}
	t.Run("Terraform fails", func(t *testing.T) {
		l := newLab(t, rule{Match: "^terraform destroy", Err: "DependencyViolation"}).on()
		l.run("down").want(false, "DependencyViolation")
		if l.read("kube/admin.config") == "" {
			t.Error("the kubeconfig was deleted, and the lab is still on")
		}
	})
	t.Run("another region", func(t *testing.T) {
		l := newLab(t).on()
		l.env = []string{"REGION=sa-east-1"}
		l.write("hack/eks/lab.tfplan", "x")
		for _, cmd := range []string{"down", "plan", "up", "check", "access-key"} {
			r := l.run(cmd)
			r.want(false, "REGION=us-east-2")
			r.never("terraform", "aws")
		}
	})
	t.Run("another region, and the state is not here", func(t *testing.T) {
		l := newLab(t)
		l.write("kube/admin.config", "clusters:\n- name: arn:aws:eks:sa-east-1:111122223333:cluster/triagem-lab\ncontexts:\n- context:\n    cluster: arn:aws:eks:sa-east-1:111122223333:cluster/triagem-lab\n")
		for _, cmd := range []string{"down", "check"} {
			r := l.run(cmd)
			r.want(false, "the lab is in sa-east-1, not in us-east-2: run again with REGION=sa-east-1")
			r.never("terraform", "aws")
		}
		if l.read("kube/admin.config") == "" {
			t.Error("the kubeconfig was deleted, and it is what tells where the lab is")
		}
		l.env = []string{"REGION=sa-east-1", "EKSLAB_REGION=sa-east-1"}
		l.run("down").want(true, "Nothing left in sa-east-1")
	})
	t.Run("another account", func(t *testing.T) {
		l := newLab(t, rule{Match: "^aws sts get-caller-identity", Out: "999999999999\n"}).on()
		for _, cmd := range []string{"down", "check", "access-key"} {
			r := l.run(cmd)
			r.want(false, "is in the account 999999999999, and the lab is in 111122223333")
			if len(r.calls) != 1 {
				t.Errorf("%s: calls after the wrong account: %v", cmd, r.calls)
			}
		}
		l.rules = []rule{{Match: "^aws sts get-caller-identity", Err: "ExpiredToken"}}
		l.run("check").want(false, "ExpiredToken", "cannot tell the AWS account")
		if l.read("kube/admin.config") == "" {
			t.Error("the kubeconfig was deleted, and the lab is still on")
		}
	})
	t.Run("the keys of the test user", func(t *testing.T) { // Terraform does not know them, and AWS deletes no user with a key
		list := rule{Match: "^aws iam list-access-keys --user-name triagem-lab-person ", Out: "a warning of the CLI\ntriagem-lab-person\tKEY1\ntriagem-lab-person\tKEY2\n"}
		deleted := rule{Match: "^aws iam delete-access-key --user-name triagem-lab-person --access-key-id KEY[12]$"}
		l := newLab(t, list, deleted).on()
		r := l.run("down")
		r.want(true)
		r.inOrder("kubectl delete namespace", "aws iam delete-access-key --user-name triagem-lab-person --access-key-id KEY1", "aws iam delete-access-key --user-name triagem-lab-person --access-key-id KEY2", destroy)

		l = newLab(t, list, deleted).on() // also without emptying the cluster
		l.env = []string{"SKIP_CLEANUP=1"}
		r = l.run("down")
		r.want(true)
		r.inOrder("aws iam delete-access-key", destroy)

		l = newLab(t, rule{Match: "^aws iam list-access-keys", Err: "An error occurred (NoSuchEntity) when calling the ListAccessKeys operation: The user with name triagem-lab-person cannot be found."}).on()
		r = l.run("down")
		r.want(true)
		r.inOrder("aws iam list-access-keys", destroy)
		r.never("aws iam delete-access-key")

		for _, refused := range []rule{{Match: "^aws iam list-access-keys", Err: "AccessDenied"}, {Match: "^aws iam delete-access-key", Err: "AccessDenied"}} {
			l = newLab(t, refused, list).on()
			r = l.run("down")
			r.want(false, "AccessDenied")
			r.never("terraform destroy")
		}
	})
	t.Run("something is left", func(t *testing.T) {
		l := newLab(t, rule{Match: "^aws ec2 describe-volumes", Out: "vol-1\t10\tavailable\n"}).on()
		r := l.run("down")
		r.want(false, "vol-1", "still exists")
		r.inOrder(destroy, lastCheck)
		if l.read("kube/admin.config") == "" {
			t.Error("the kubeconfig was deleted, and something is left")
		}
	})
	t.Run("a file of someone else", func(t *testing.T) {
		l := newLab(t).on()
		l.write("kube/notes.txt", "mine")
		r := l.run("down")
		r.want(true, "has other files", "Nothing left")
		if l.read("kube/notes.txt") != "mine" || l.read("kube/admin.config") != "" {
			t.Error("only the files of the lab should be deleted")
		}
	})
}

func TestCheck(t *testing.T) {
	l := newLab(t)
	r := l.run("check")
	r.want(true, "Nothing left in us-east-2, account 111122223333.")
	r.never("terraform", "kubectl")
	queries := len(r.calls)
	lists := r.calls[1:] // the first asks for the account
	if len(lists) < 14 {
		t.Errorf("only %d lists", len(lists))
	}
	l.rules = []rule{{Match: "^aws sqs list-queues", Out: "None\n"}}
	l.run("check").want(true)

	// Each kind of resource, alone, is enough to fail. An error is not an empty list.
	for _, call := range lists {
		call = "^" + regexp.QuoteMeta(call)
		l.rules = []rule{{Match: call, Out: "forgotten-1\n"}}
		r := l.run("check")
		r.want(false, "forgotten-1", "still exists in us-east-2")
		if len(r.calls) != queries {
			t.Errorf("%s: %d of %d lists: the others were not looked at", call, len(r.calls), queries)
		}
		l.rules = []rule{{Match: call, Err: "AccessDenied"}}
		r = l.run("check")
		r.want(false, "cannot list")
		if strings.Contains(r.out, "Nothing left") {
			t.Errorf("%s: an error was taken for an empty list", call)
		}
	}
}

// The account comes from terraform.tfvars, which a person writes.
func TestAccount(t *testing.T) {
	for content, ok := range map[string]bool{
		"account_id = \"111122223333\"":                                    true,
		"region = \"x\"\n  account_id=\"111122223333\" # personal\n":       true,
		"# account_id = \"999999999999\"\naccount_id = \"111122223333\"\n": true,
		"# account_id = \"111122223333\"":                                  false,
		"account_id = \"1111\"":                                            false,
		"":                                                                 false,
	} {
		l := newLab(t)
		l.write("hack/eks/terraform.tfvars", content)
		for _, cmd := range []string{"check", "plan"} {
			r := l.run(cmd)
			if r.ok != ok || !ok && (!strings.Contains(r.out, "fill in the account") || len(r.calls) != 0) {
				t.Errorf("%s with %q: worked = %t, calls %v\n%s", cmd, content, r.ok, r.calls, r.out)
			}
		}
	}
}

// The script passes its region to Terraform. A plan made without the script has the other
// default, and a lab in a region where the script does not look.
func TestDefaultRegion(t *testing.T) {
	in := func(file, pattern string) string {
		data, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			t.Fatal(err)
		}
		m := regexp.MustCompile(pattern).FindSubmatch(data)
		if m == nil {
			t.Fatalf("no region in %s", file)
		}
		return string(m[1])
	}
	script, terraform := in("hack/eks-lab.sh", `REGION="\$\{REGION:-([a-z0-9-]+)\}"`), in("hack/eks/variables.tf", `variable "region" \{[^}]*default\s*= "([a-z0-9-]+)"`)
	if script != "us-east-2" || terraform != script {
		t.Errorf("the script uses %q and Terraform %q, want us-east-2 in both", script, terraform)
	}
}

func TestUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"destroy"}} {
		r := newLab(t).run(args...)
		r.want(false, "usage:")
		if len(r.calls) != 0 {
			t.Errorf("calls: %v", r.calls)
		}
	}
}
