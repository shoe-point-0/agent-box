package compose

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shoe-point-0/agent-box/internal/contract"
	"github.com/shoe-point-0/agent-box/internal/testutil"
	"go.yaml.in/yaml/v3"
)

func TestMixedOverrideAndPolicy(t *testing.T) {
	p := contract.Plan{WorkspaceService: contract.WorkspaceServicePlan{Name: "writer"}, Mounts: []contract.MountPlan{{Path: "/work", Services: []string{"writer"}, Writable: true}, {Path: "/work", Services: []string{"reader"}}, {Path: "/git", Services: []string{"writer", "reader"}}}}
	rendered, err := renderOverride(p, 1, []string{"writer", "reader", "unlisted"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Services map[string]struct {
			Volumes []struct {
				Source   string `yaml:"source"`
				ReadOnly bool   `yaml:"read_only"`
			} `yaml:"volumes"`
		} `yaml:"services"`
	}
	if err := yaml.Unmarshal(rendered, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Services["unlisted"].Volumes) != 0 {
		t.Fatal("unlisted grant")
	}
	for _, name := range []string{"writer", "reader"} {
		grants := doc.Services[name].Volumes
		if len(grants) != 2 || grants[0].Source != "/git" || !grants[0].ReadOnly || grants[1].Source != "/work" || grants[1].ReadOnly != (name == "reader") {
			t.Fatalf("wrong %s grants: %#v", name, grants)
		}
	}
	model := `{"services":{"writer":{"volumes":[{"type":"bind","source":"/git","target":"/git","read_only":true},{"type":"bind","source":"/work","target":"/work","read_only":false}]},"reader":{"volumes":[{"type":"bind","source":"/git","target":"/git","read_only":true},{"type":"bind","source":"/work","target":"/work","read_only":true}]},"unlisted":{}}}`
	if err := validatePolicy([]byte(model), p, true); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{strings.ReplaceAll(model, `"read_only":true`, `"read_only":false`), strings.Replace(model, `"reader":`, `"absent":`, 1)} {
		if err := validatePolicy([]byte(bad), p, true); err == nil {
			t.Fatal("accepted changed grants")
		}
	}
}

func TestMixedRuntimePathEvidence(t *testing.T) {
	root := testutil.TempDir(t)
	work := filepath.Join(root, "work")
	if err := os.Mkdir(work, 0700); err != nil {
		t.Fatal(err)
	}
	p := contract.Plan{Mounts: []contract.MountPlan{{Path: work, Services: []string{"writer"}, Writable: true}, {Path: work, Services: []string{"reader"}}}}
	result := Result{RootPath: filepath.Join(root, "root"), OverridePath: filepath.Join(root, "override"), ResolvedModelPath: filepath.Join(root, "resolved")}
	for _, path := range []string{result.RootPath, result.OverridePath, result.ResolvedModelPath} {
		if err := os.WriteFile(path, []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	evidence, err := RecordRuntimePaths(p, result)
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyRuntimePaths(p, result, evidence); err != nil {
		t.Fatal(err)
	}
	collision := result
	collision.RootPath = work
	if _, err := RecordRuntimePaths(p, collision); err == nil {
		t.Fatal("deduplicated artifact collision")
	}
	if err := os.Rename(work, work+"-old"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(work, 0700); err != nil {
		t.Fatal(err)
	}
	if err := VerifyRuntimePaths(p, result, evidence); err == nil {
		t.Fatal("accepted replaced root")
	}
}
