package plan_test

import (
	"testing"

	"github.com/shoe-point-0/agent-box/internal/manifest"
	"github.com/shoe-point-0/agent-box/internal/mountplan"
	"github.com/shoe-point-0/agent-box/internal/plan"
)

func TestMixedGrantsRemainDigestBound(t *testing.T) {
	input, _ := fixtureInput(t)
	repository := input.Workspace.Spec.Mounts[0].Repository
	input.Workspace.Spec.Mounts = []manifest.Mount{{Repository: repository, Services: []string{input.Workspace.Spec.WorkspaceService.Name}, Mode: "read-write"}, {Repository: repository, Services: []string{"reader"}, Mode: "read-only"}}
	first, _, err := plan.Compile(input)
	if err != nil {
		t.Fatal(err)
	}
	matrix, err := mountplan.Project(first.Mounts)
	if err != nil || !matrix.Mixed {
		t.Fatalf("missing mixed projection: %#v %v", matrix, err)
	}
	input.Workspace.Spec.Mounts[1].Mode = "read-write"
	second, _, err := plan.Compile(input)
	if err != nil {
		t.Fatal(err)
	}
	if first.PlanDigest == second.PlanDigest {
		t.Fatal("service permission change did not change digest")
	}
	input.Workspace.Spec.Mounts[1].Services = []string{input.Workspace.Spec.WorkspaceService.Name}
	input.Workspace.Spec.Mounts[1].Mode = "read-only"
	if _, _, err := plan.Compile(input); err == nil {
		t.Fatal("accepted contradictory grant")
	}
}
