package service

import (
	"time"

	"greenpark/legalpermit/internal/domain"
)

// ResetProses clears only PROCESS data (item status + review metadata),
// preserving all MASTER data including manually added projects. Only CEO /
// Kadep may reset. Backs the "Reset Proses" action.
func (s *Service) ResetProses(role string) error {
	if !canManage(role) {
		return ErrForbidden
	}
	s.repo.ResetProses()
	return nil
}

// ResetMaster rebuilds the MASTER portfolio back to the seeded projects
// (dropping any added project) and clears process data too. Only CEO / Kadep
// may reset. Backs the "Reset Master" action.
func (s *Service) ResetMaster(role string) error {
	if !canManage(role) {
		return ErrForbidden
	}
	s.repo.ResetMaster()
	return nil
}

// SeedDemo replaces all dynamic data with a realistic sample set so the
// dashboard is populated for demos and first runs: varied item progress across
// the portfolio. Only CEO / Kadep may seed.
func (s *Service) SeedDemo(role string) error {
	if !canManage(role) {
		return ErrForbidden
	}
	s.seedDemo()
	return nil
}

// SeedDemoSystem runs the demo seed without a permission check. Intended for
// startup wiring (see cmd/server) so a freshly started server already shows
// data; it is not exposed over HTTP.
func (s *Service) SeedDemoSystem() { s.seedDemo() }

// statusCycle is the deterministic progression used to spread item statuses so
// the seeded portfolio shows a believable mix rather than all-or-nothing.
var statusCycle = []domain.TaskStatus{
	domain.StatusDone, domain.StatusDone, domain.StatusReview,
	domain.StatusProgress, domain.StatusProgress, domain.StatusTodo,
}

func (s *Service) seedDemo() {
	s.repo.ResetMaster()
	at := s.now().Format(time.RFC3339)

	// Spread item statuses deterministically. Lower-numbered (older) projects
	// are further along; later items in each tree lag behind earlier ones.
	for _, p := range s.repo.Projects() {
		for i, it := range p.Items {
			idx := (p.No + i) % len(statusCycle)
			if p.No%4 == 0 {
				idx = (idx + 3) % len(statusCycle)
			}
			status := statusCycle[idx]
			if status == domain.StatusTodo {
				continue
			}
			itemID := it.ID
			s.repo.MutateItem(p.ID, itemID, func(t *domain.Item) {
				t.Status = status
				t.UpdatedAt = at
				if status == domain.StatusDone {
					t.ApprovedBy = "kadep"
					t.ApprovedAt = at
				}
			})
		}
	}
}
