package state

import (
	"reflect"
	"testing"

	"github.com/shoe-point-0/agent-box/internal/contract"
	"github.com/shoe-point-0/agent-box/internal/mountplan"
)

func TestMixedRemovalSnapshotRoundTrip(t *testing.T) {
	store := openTestStore(t)
	snapshot := testRemovalSnapshot()
	p := &snapshot.ComposeSpec.Plan
	p.Mounts = append(p.Mounts, contract.MountPlan{Path: p.Mounts[0].Path, Services: []string{"reader"}})
	exports, err := mountplan.RuntimeExports(*p)
	if err != nil {
		t.Fatal(err)
	}
	snapshot.LimaSpec.Mounts = exports
	snapshot.ComposeSpec.RuntimeHost.Mounts = exports
	seedCurrentGeneration(t, store, snapshot.BoxID, snapshot.Generation, string(snapshot.PlanDigest))
	if err := store.SaveRemovalSnapshot(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	got, found, err := store.CurrentRemovalSnapshot(t.Context(), snapshot.BoxID)
	if err != nil || !found || !reflect.DeepEqual(got, snapshot) {
		t.Fatalf("round trip: found=%t err=%v", found, err)
	}
	bad := cloneRemovalSnapshot(snapshot)
	bad.LimaSpec.Mounts[0].Writable = !bad.LimaSpec.Mounts[0].Writable
	if err := validateLimaRemovalSpec(bad); err == nil {
		t.Fatal("accepted changed export")
	}
}
