package main

import (
	"github.com/spf13/cobra"

	"github.com/pcechetto/triagem/internal/collect"
	"github.com/pcechetto/triagem/internal/i18n"
	"github.com/pcechetto/triagem/internal/kube"
)

// completing tells whether the shell is asking for completions, with a line that the person
// has not finished writing.
func completing(args []string) bool {
	return len(args) > 0 && (args[0] == cobra.ShellCompRequestCmd || args[0] == cobra.ShellCompNoDescRequestCmd)
}

// completeFlags says what Tab offers. Nothing here calls the cluster: a slow VPN would hold
// the terminal at each Tab. For this reason the targets are not offered.
func completeFlags(root *cobra.Command, o *options) {
	// Without this, the shell offers the files of the folder as targets.
	root.CompletionOptions.SetDefaultShellCompDirective(cobra.ShellCompDirectiveNoFileComp)

	langs := make([]cobra.Completion, len(i18n.Supported))
	for i, l := range i18n.Supported {
		langs[i] = string(l)
	}
	file := cobra.FixedCompletions(nil, cobra.ShellCompDirectiveDefault)
	complete(root, "lang", cobra.FixedCompletions(langs, cobra.ShellCompDirectiveNoFileComp))
	complete(root, "kubeconfig", file)
	complete(root, "output-dir", cobra.FixedCompletions(nil, cobra.ShellCompDirectiveFilterDirs))
	complete(root, "context", func(*cobra.Command, []string, string) ([]cobra.Completion, cobra.ShellCompDirective) {
		return kube.Contexts(o.kubeOptions(false)), cobra.ShellCompDirectiveNoFileComp
	})
	for _, cmd := range root.Commands() {
		switch cmd.Name() {
		case "collect":
			complete(cmd, "type", cobra.FixedCompletions([]cobra.Completion{collect.KindAuto, collect.KindPod, collect.KindDeploy}, cobra.ShellCompDirectiveNoFileComp))
		case "serve":
			for _, name := range []string{"alert-token-file", "read-token-file", "tls-cert", "tls-key"} {
				complete(cmd, name, file)
			}
		}
	}
}

// complete registers what Tab offers for a flag. The only error is a flag that does not
// exist, or registered twice: a mistake in this file, which any test shows.
func complete(cmd *cobra.Command, flag string, f cobra.CompletionFunc) {
	if err := cmd.RegisterFlagCompletionFunc(flag, f); err != nil {
		panic(err)
	}
}
