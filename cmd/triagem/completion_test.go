package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompletion(t *testing.T) {
	kubeconfig := filepath.Join(t.TempDir(), "config")
	const eks = "arn:aws:eks:us-east-1:111122223333:cluster/shop"
	config := "apiVersion: v1\nkind: Config\ncontexts: [{name: prod, context: {}}, {name: \"" + eks + "\", context: {}}]\n"
	if err := os.WriteFile(kubeconfig, []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	const files, noFiles, dirs = ":0", ":4", ":16" // ShellCompDirective
	for _, c := range []struct {
		args []string
		want []string
	}{
		{[]string{"collect", "api", "--kubeconfig", kubeconfig, "--context", ""}, []string{eks, "prod", noFiles}},
		{[]string{"--kubeconfig", kubeconfig, "--context", "pr"}, []string{eks, "prod", noFiles}}, // the shell filters by what was typed
		{[]string{"--kubeconfig", kubeconfig + "-none", "--context", ""}, []string{noFiles}},
		{[]string{"collect", "--type", ""}, []string{"auto", "pod", "deploy", noFiles}},
		{[]string{"collect", "--lang", ""}, []string{"en", "pt-BR", noFiles}},
		{[]string{"collect", ""}, []string{noFiles}}, // a target is not a file
		{[]string{"node", ""}, []string{noFiles}},
		{[]string{"--kubeconfig", ""}, []string{files}},
		{[]string{"--output-dir", ""}, []string{dirs}},
		{[]string{"serve", "--tls-cert", ""}, []string{files}},
	} {
		stdout, _, err := triagem(t, append([]string{"__completeNoDesc"}, c.args...)...)
		if got := strings.Fields(stdout); err != nil || strings.Join(got, " ") != strings.Join(c.want, " ") {
			t.Errorf("%q: got %q, want %q (%v)", c.args, got, c.want, err)
		}
	}
}

func TestCompleting(t *testing.T) {
	for _, c := range []struct {
		args []string
		want bool
	}{{nil, false}, {[]string{"collect", "__complete"}, false}, {[]string{"__complete", "--lang", "p"}, true}, {[]string{"__completeNoDesc"}, true}} {
		if got := completing(c.args); got != c.want {
			t.Errorf("%q: %v", c.args, got)
		}
	}
}

func TestKubeconfigThatDoesNotExist(t *testing.T) {
	_, _, err := triagem(t, "collect", "lab/app", "--kubeconfig", filepath.Join(t.TempDir(), "none"))
	if err == nil || !strings.Contains(err.Error(), "\n  -> check the path in --kubeconfig, or leave the flag out") {
		t.Errorf("%v", err)
	}
}
