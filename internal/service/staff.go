package service

import (
	"math"

	"greenpark/legalpermit/internal/domain"
)

// StaffMember is one department account enriched with its current workload.
// CEO / Kadep are listed for the org view but carry no deliverable items; the
// legal / permit staff own the items.
type StaffMember struct {
	Username   string `json:"username"`
	Name       string `json:"name"`
	Role       string `json:"role"`
	RoleLabel  string `json:"roleLabel"`
	IsPIC      bool   `json:"isPic"`
	Total      int    `json:"total"`      // items assigned
	Done       int    `json:"done"`       // items completed
	InProgress int    `json:"inProgress"` // progress + review
	Progress   int    `json:"progress"`   // 0-100, weighted
}

var roleLabels = map[string]string{
	domain.RoleCEO:         "Direktur Utama",
	domain.RoleKadep:       "Kepala Departemen",
	domain.RoleLegalPermit: "Staff Legal & Perizinan",
}

// Staff returns the department roster with per-staff workload statistics,
// backing the "Tim / Staff" view.
func (s *Service) Staff() []StaffMember {
	total := map[string]int{}
	done := map[string]int{}
	inprog := map[string]int{}
	weight := map[string]float64{}
	for _, p := range s.repo.Projects() {
		for _, it := range p.Items {
			total[it.PIC]++
			weight[it.PIC] += it.Status.Weight()
			switch it.Status {
			case domain.StatusDone:
				done[it.PIC]++
			case domain.StatusProgress, domain.StatusReview:
				inprog[it.PIC]++
			}
		}
	}

	out := []StaffMember{}
	for _, u := range s.repo.Users() {
		isPIC := u.Role == domain.RoleLegalPermit
		m := StaffMember{
			Username:   u.Username,
			Name:       u.Name,
			Role:       u.Role,
			RoleLabel:  roleLabels[u.Role],
			IsPIC:      isPIC,
			Total:      total[u.Username],
			Done:       done[u.Username],
			InProgress: inprog[u.Username],
		}
		if m.Total > 0 {
			m.Progress = int(math.Round(weight[u.Username] / float64(m.Total) * 100))
		}
		out = append(out, m)
	}
	return out
}
