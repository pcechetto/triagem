// Package rancherlab runs hack/rancher-lab.sh with a simulated docker.
package rancherlab

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// docker has the containers and the network of $EXISTS, logs what it deletes, and fails in
// the command of $FAILS.
const docker = `#!/usr/bin/env bash
if [[ -n "$FAILS" && "$*" == "$FAILS"* ]]; then echo "input/output error" >&2; exit 1; fi
case "$*" in
  "ps -aq "*) [[ -z "$EXISTS" ]] || printf 'c1\nc2\n' ;;
  "network ls -q "*) [[ -z "$EXISTS" ]] || echo n1 ;;
  "rm "*|"network rm "*) echo "$*" >> "$LOG" ;;
  *) echo "unexpected: docker $*" >&2; exit 97 ;;
esac
`

func TestDown(t *testing.T) {
	for _, tc := range []struct {
		name, exists, fails, deleted string
	}{
		{name: "a lab", exists: "yes", deleted: "rm -fv c1 c2\nnetwork rm n1\n"},
		{name: "no lab"},
		{name: "docker does not answer", exists: "yes", fails: "ps"},
		{name: "a container stays", exists: "yes", fails: "rm"},
		{name: "the network stays", exists: "yes", fails: "network rm", deleted: "rm -fv c1 c2\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmp := t.TempDir()
			dir, log := filepath.Join(tmp, "lab"), filepath.Join(tmp, "log")
			write(t, filepath.Join(tmp, "docker"), docker, 0o755)
			if err := os.Mkdir(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			for _, f := range []string{"direct.config", "admin.password", "ca.pem"} {
				write(t, filepath.Join(dir, f), "x", 0o600)
			}
			cmd := exec.Command("bash", "../../hack/rancher-lab.sh", "down")
			cmd.Env = append(os.Environ(), "PATH="+tmp+string(os.PathListSeparator)+os.Getenv("PATH"),
				"DIR="+dir, "LOG="+log, "EXISTS="+tc.exists, "FAILS="+tc.fails)
			out, err := cmd.CombinedOutput()

			deleted, _ := os.ReadFile(log)
			if string(deleted) != tc.deleted {
				t.Errorf("deleted %q, want %q", deleted, tc.deleted)
			}
			_, statErr := os.Stat(filepath.Join(dir, "direct.config"))
			if tc.fails == "" {
				if err != nil || !os.IsNotExist(statErr) {
					t.Errorf("down: %v, kubeconfig: %v\n%s", err, statErr, out)
				}
				return
			}
			if err == nil || !strings.Contains(string(out), "input/output error") {
				t.Errorf("the error of docker is not told: %v\n%s", err, out)
			}
			if statErr != nil {
				t.Errorf("the kubeconfig of a lab that is still there: %v", statErr)
			}
		})
	}
}

func write(t *testing.T, name, text string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(name, []byte(text), mode); err != nil {
		t.Fatal(err)
	}
}
