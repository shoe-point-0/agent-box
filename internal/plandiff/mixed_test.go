package plandiff_test

import (
	"testing"

	"github.com/shoe-point-0/agent-box/internal/contract"
	"github.com/shoe-point-0/agent-box/internal/plandiff"
)

func TestMountTransitionsRequireFreshBox(t *testing.T) {
	mixed := func(p *contract.Plan) {
		p.Mounts = append(p.Mounts, contract.MountPlan{Path: p.Mounts[0].Path, Services: []string{"reader"}})
	}
	for _, tc := range []struct {
		name          string
		before, after func(*contract.Plan)
		want          plandiff.Class
	}{
		{"enter mixed", nil, mixed, plandiff.ClassConflict},
		{"leave mixed", mixed, nil, plandiff.ClassConflict},
		{"changed mixed recipient", mixed, func(p *contract.Plan) { mixed(p); p.Mounts[1].Services = []string{"another-reader"} }, plandiff.ClassConflict},
		{"physical mode", nil, func(p *contract.Plan) { p.Mounts[0].Writable = false }, plandiff.ClassConflict},
		{"physical path", nil, func(p *contract.Plan) { p.Mounts[0].Path = "/boxes/another" }, plandiff.ClassConflict},
		{"single mode recipient", nil, func(p *contract.Plan) { p.Mounts[0].Services = append(p.Mounts[0].Services, "reader") }, plandiff.ClassInPlace},
	} {
		t.Run(tc.name, func(t *testing.T) {
			current, desired := basePlan(), basePlan()
			if tc.before != nil {
				tc.before(&current)
			}
			if tc.after != nil {
				tc.after(&desired)
			}
			desired.PlanDigest = digest('b')
			got := plandiff.Compare(&current, &desired, plandiff.Observation{})
			if got.Classification != tc.want {
				t.Fatalf("got %#v want %s", got, tc.want)
			}
		})
	}
	current := basePlan()
	mixed(&current)
	desired := clonePlan(t, current)
	if got := plandiff.Compare(&current, &desired, plandiff.Observation{}); got.Classification != plandiff.ClassNoOp {
		t.Fatalf("unchanged mixed rejected: %#v", got)
	}
}
