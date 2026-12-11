// Package mountplan derives physical exports and service access from immutable grants.
// Projection does not replace filesystem ownership or ancestor identity proofs.
package mountplan

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"

	"github.com/shoe-point-0/agent-box/internal/contract"
)

// Matrix keeps physical write capability separate from individual service access.
type Matrix struct {
	Exports   []contract.MountPlan
	ByService map[string][]contract.MountPlan
	Mixed     bool
}

// Project validates canonical, coalesced Plan rows without modifying them.
// Opposing grants for one service are errors, never last-row-wins.
func Project(rows []contract.MountPlan) (Matrix, error) {
	result := Matrix{ByService: make(map[string][]contract.MountPlan)}
	type modes struct{ reader, writer bool }
	paths := make(map[string]modes)
	type grant struct{ service, path string }
	seen := make(map[grant]bool)
	for _, row := range rows {
		if !filepath.IsAbs(row.Path) || filepath.Clean(row.Path) != row.Path || row.Path == string(filepath.Separator) || strings.ContainsAny(row.Path, "\x00\r\n") {
			return Matrix{}, errors.New("mount path must be a non-root canonical absolute path")
		}
		if len(row.Services) == 0 {
			return Matrix{}, errors.New("mount has no services")
		}
		mode := paths[row.Path]
		if (row.Writable && mode.writer) || (!row.Writable && mode.reader) {
			return Matrix{}, errors.New("mount set contains a duplicate path and mode")
		}
		mode.writer = mode.writer || row.Writable
		mode.reader = mode.reader || !row.Writable
		paths[row.Path] = mode
		result.Mixed = result.Mixed || (mode.reader && mode.writer)
		for _, service := range row.Services {
			if strings.TrimSpace(service) == "" || strings.ContainsAny(service, "\x00\r\n") {
				return Matrix{}, errors.New("mount service is invalid")
			}
			key := grant{service, row.Path}
			if seen[key] {
				return Matrix{}, errors.New("duplicate or conflicting service grant for one mount path")
			}
			seen[key] = true
			result.ByService[service] = append(result.ByService[service], contract.MountPlan{Path: row.Path, Writable: row.Writable})
		}
	}
	for path, mode := range paths {
		for parent := filepath.Dir(path); parent != string(filepath.Separator); parent = filepath.Dir(parent) {
			if _, ok := paths[parent]; ok {
				return Matrix{}, errors.New("managed mount roots overlap")
			}
		}
		result.Exports = append(result.Exports, contract.MountPlan{Path: path, Writable: mode.writer})
	}
	compare := func(a, b contract.MountPlan) int { return strings.Compare(a.Path, b.Path) }
	slices.SortFunc(result.Exports, compare)
	for _, grants := range result.ByService {
		slices.SortFunc(grants, compare)
	}
	return result, nil
}

// RuntimeExports preserves historical single-mode snapshot annotations and order.
// Mixed-mode exports carry no service authority; containers consume ByService.
func RuntimeExports(plan contract.Plan) ([]contract.MountPlan, error) {
	matrix, err := Project(plan.Mounts)
	if err != nil {
		return nil, err
	}
	if matrix.Mixed {
		return matrix.Exports, nil
	}
	exports := slices.Clone(plan.Mounts)
	for i := range exports {
		exports[i].Services = slices.Clone(plan.Mounts[i].Services)
	}
	return exports, nil
}
