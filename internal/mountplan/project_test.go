package mountplan

import (
	"reflect"
	"testing"

	"github.com/shoe-point-0/agent-box/internal/contract"
)

func TestProjection(t *testing.T) {
	rows := []contract.MountPlan{{Path: "/work", Services: []string{"writer"}, Writable: true}, {Path: "/git", Services: []string{"writer", "reader"}}, {Path: "/work", Services: []string{"reader"}}}
	got, err := Project(rows)
	if err != nil {
		t.Fatal(err)
	}
	want := []contract.MountPlan{{Path: "/git"}, {Path: "/work", Writable: true}}
	if !reflect.DeepEqual(got.Exports, want) {
		t.Fatalf("exports: %#v", got.Exports)
	}
	if !reflect.DeepEqual(got.ByService["reader"], []contract.MountPlan{{Path: "/git"}, {Path: "/work"}}) || len(got.ByService["unlisted"]) != 0 {
		t.Fatalf("grants: %#v", got.ByService)
	}
	rows[0], rows[2] = rows[2], rows[0]
	again, err := Project(rows)
	if err != nil || !reflect.DeepEqual(got, again) {
		t.Fatalf("order-dependent: %#v %v", again, err)
	}
}

func TestInvalidProjection(t *testing.T) {
	for _, rows := range [][]contract.MountPlan{
		{{Path: "/work", Services: []string{"writer"}}, {Path: "/work", Services: []string{"writer"}, Writable: true}},
		{{Path: "/work", Services: []string{"writer", "writer"}}},
		{{Path: "/work", Services: []string{"writer"}}, {Path: "/work", Services: []string{"reader"}}},
		{{Path: "/work", Services: []string{"writer"}}, {Path: "/work/nested", Services: []string{"reader"}}},
		{{Path: "/", Services: []string{"writer"}}},
		{{Path: "relative", Services: []string{"writer"}}},
		{{Path: "/work"}},
	} {
		if _, err := Project(rows); err == nil {
			t.Fatalf("accepted %#v", rows)
		}
	}
}

func TestLegacyExports(t *testing.T) {
	p := contract.Plan{Mounts: []contract.MountPlan{{Path: "/work", Services: []string{"writer"}, Writable: true}, {Path: "/git", Services: []string{"writer"}}}}
	got, err := RuntimeExports(p)
	if err != nil || !reflect.DeepEqual(got, p.Mounts) {
		t.Fatalf("legacy changed: %#v %v", got, err)
	}
	got[0].Services[0] = "mutated"
	if p.Mounts[0].Services[0] != "writer" {
		t.Fatal("aliased input")
	}
}
