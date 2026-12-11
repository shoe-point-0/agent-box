package filesystem_test

import (
	"testing"

	"github.com/shoe-point-0/agent-box/internal/compose"
	"github.com/shoe-point-0/agent-box/internal/contract"
	"github.com/shoe-point-0/agent-box/internal/filesystem"
)

func TestMixedPhysicalAndServiceObservations(t *testing.T) {
	p, o := exactFixture()
	p.Mounts = append(p.Mounts, contract.MountPlan{Path: "/boxes/worktree", Services: []string{"reader"}})
	o.Docker.Containers = append(o.Docker.Containers, compose.ContainerObservation{ID: "reader-1", Service: "reader", Mounts: []compose.MountObservation{{Type: "bind", Source: "/boxes/worktree", Destination: "/boxes/worktree"}}}, compose.ContainerObservation{ID: "unlisted-1", Service: "unlisted"})
	o.ContainerMountInfo["reader-1"] = mountInfo(mount("/", true), mount("/boxes/worktree", false))
	o.ContainerMountInfo["unlisted-1"] = mountInfo(mount("/", true))
	if err := filesystem.Verify(p, o); err != nil {
		t.Fatal(err)
	}
	t.Run("reader write escalation", func(t *testing.T) {
		o.Docker.Containers[1].Mounts[0].ReadWrite = true
		defer func() { o.Docker.Containers[1].Mounts[0].ReadWrite = false }()
		if err := filesystem.Verify(p, o); err == nil {
			t.Fatal("accepted escalation")
		}
	})
	t.Run("unlisted kernel mount", func(t *testing.T) {
		o.ContainerMountInfo["unlisted-1"] = mountInfo(mount("/", true), mount("/boxes/worktree", false))
		defer func() { o.ContainerMountInfo["unlisted-1"] = mountInfo(mount("/", true)) }()
		if err := filesystem.Verify(p, o); err == nil {
			t.Fatal("accepted unlisted mount")
		}
	})
	t.Run("duplicate physical export", func(t *testing.T) {
		o.Lima = append(o.Lima, o.Lima[0])
		if err := filesystem.Verify(p, o); err == nil {
			t.Fatal("accepted duplicate export")
		}
	})
}
