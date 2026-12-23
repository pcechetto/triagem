package ekslab

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

// planned are the types of resource that the lab creates. A new one can cost money, or
// stay after "down": look at both, and at the lists of "check", before adding it here.
var planned = []string{
	"aws_ecr_repository", "aws_ecr_repository_policy",
	"aws_eks_access_entry", "aws_eks_access_policy_association", "aws_eks_addon", "aws_eks_cluster", "aws_eks_node_group", "aws_eks_pod_identity_association",
	"aws_iam_role", "aws_iam_role_policy", "aws_iam_role_policy_attachment", "aws_iam_user", "aws_iam_user_policy",
	"aws_internet_gateway", "aws_launch_template", "aws_route", "aws_route_table", "aws_route_table_association",
	"aws_security_group", "aws_security_group_rule", "aws_subnet", "aws_vpc",
	"null_resource", "time_sleep",
}

var plannedForKarpenter = []string{"aws_cloudwatch_event_rule", "aws_cloudwatch_event_target", "aws_iam_policy", "aws_sqs_queue", "aws_sqs_queue_policy"}

// TestPlannedResources reads the plans of "terraform test", made with a simulated AWS.
// It needs terraform and "terraform init" in hack/eks, as the job eks-lab of CI does.
func TestPlannedResources(t *testing.T) {
	dir := filepath.Join(root, "hack/eks")
	_, noTerraform := exec.LookPath("terraform")
	_, noInit := os.Stat(filepath.Join(dir, ".terraform"))
	if noTerraform != nil || noInit != nil {
		if os.Getenv("EKSLAB_TERRAFORM") != "" {
			t.Fatalf("terraform: %v, init: %v", noTerraform, noInit)
		}
		t.Skip("needs terraform, and terraform init in hack/eks")
	}
	cmd := exec.Command("terraform", "test", "-json", "-verbose")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("terraform test: %v\n%s", err, out)
	}
	plans := 0
	for _, line := range bytes.Split(bytes.TrimSpace(out), []byte("\n")) {
		var message struct {
			Run  string `json:"@testrun"`
			Plan *struct {
				Changes []struct {
					Type   string `json:"type"`
					Mode   string `json:"mode"`
					Change struct {
						After struct {
							VPC []struct {
								CIDRs []string `json:"public_access_cidrs"`
							} `json:"vpc_config"`
							Machines []string `json:"instance_types"`
							Scaling  []struct {
								Max int `json:"max_size"`
							} `json:"scaling_config"`
							Encryption []any    `json:"encryption_config"`
							Logs       []string `json:"enabled_cluster_log_types"`
							Upgrade    []struct {
								Support string `json:"support_type"`
							} `json:"upgrade_policy"`
						} `json:"after"`
					} `json:"change"`
				} `json:"resource_changes"`
			} `json:"test_plan"`
		}
		if err := json.Unmarshal(line, &message); err != nil {
			continue // most messages are of other types, and some have other shapes
		}
		if message.Plan == nil || message.Run != "default" && message.Run != "every_part" {
			continue
		}
		plans++
		want := slices.Clone(planned)
		if message.Run == "every_part" {
			want = append(want, plannedForKarpenter...)
		}
		nodes, wantNodes := 0, 3
		if message.Run == "every_part" {
			wantNodes = 4
		}
		var got []string
		for _, c := range message.Plan.Changes {
			if c.Mode != "managed" {
				continue
			}
			got = append(got, c.Type)
			if a := c.Change.After; c.Type == "aws_eks_node_group" && len(a.Machines) == 1 && len(a.Scaling) == 1 {
				nodes += a.Scaling[0].Max
			}
			if a := c.Change.After; c.Type == "aws_eks_cluster" {
				if len(a.VPC) != 1 || !slices.Equal(a.VPC[0].CIDRs, []string{"203.0.113.7/32"}) {
					t.Errorf("%s: the API server accepts %+v, want only 203.0.113.7/32", message.Run, a.VPC)
				}
				if len(a.Encryption) != 0 || len(a.Logs) != 0 || len(a.Upgrade) != 1 || a.Upgrade[0].Support != "STANDARD" {
					t.Errorf("%s: options that cost more: %+v", message.Run, a)
				}
			}
		}
		if nodes != wantNodes { // the script counts the vCPUs from the same fields
			t.Errorf("%s: %d nodes with a type and a size, want %d", message.Run, nodes, wantNodes)
		}
		slices.Sort(got)
		slices.Sort(want)
		if got = slices.Compact(got); !slices.Equal(got, want) {
			t.Errorf("%s: types of resource\n got %v\nwant %v", message.Run, got, want)
		}
	}
	if plans != 2 {
		t.Errorf("read %d plans, want 2: the output of terraform test may have changed", plans)
	}
}
