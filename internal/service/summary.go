package service

import (
	"math"

	"greenpark/legalpermit/internal/domain"
)

// PICLoad is the workload of one legal staff member across the whole portfolio.
type PICLoad struct {
	PIC      string `json:"pic"`
	Total    int    `json:"total"`
	Done     int    `json:"done"`
	Progress int    `json:"progress"` // 0-100, weighted
}

// CategoryStat is the done/total item count for one legal category across the
// portfolio (e.g. how many "Perizinan" items are complete overall).
type CategoryStat struct {
	Category string `json:"category"`
	Done     int    `json:"done"`
	Total    int    `json:"total"`
}

// AlertCounts breaks alerts down by severity.
type AlertCounts struct {
	Red   int `json:"red"`
	Amber int `json:"amber"`
	Green int `json:"green"`
}

// Summary is the top-of-dashboard portfolio snapshot.
type Summary struct {
	Today       string         `json:"today"`
	Projects    int            `json:"projects"`
	AvgProgress int            `json:"avgProgress"`
	Items       int            `json:"items"`
	ItemsDone   int            `json:"itemsDone"`
	PICs        []PICLoad      `json:"pics"`
	Categories  []CategoryStat `json:"categories"`
	Alerts      AlertCounts    `json:"alerts"`
}

// staffUsernames returns the legal / permit staff usernames, derived from the
// user store. This keeps the framework dynamic: adding or removing a staff
// account is reflected everywhere, with no hardcoded name list. repo.Users() is
// already ordered (role, name).
func (s *Service) staffUsernames() []string {
	out := []string{}
	for _, u := range s.repo.Users() {
		if u.Role == domain.RoleLegalPermit {
			out = append(out, u.Username)
		}
	}
	return out
}

// Summary aggregates the portfolio into the headline metrics.
func (s *Service) Summary() Summary {
	projects := s.repo.Projects()

	sum := Summary{Today: s.now().Format(domain.DateLayout), Projects: len(projects)}

	picOrder := s.staffUsernames()
	loads := map[string]*PICLoad{}
	for _, pic := range picOrder {
		loads[pic] = &PICLoad{PIC: pic}
	}

	catStat := map[string]*CategoryStat{}

	var progressSum float64
	picWeight := map[string]float64{}
	for _, p := range projects {
		sum.Items += len(p.Items)
		progressSum += float64(rollupProject(p, false).Progress)
		for _, it := range p.Items {
			if it.Status == domain.StatusDone {
				sum.ItemsDone++
			}
			l, ok := loads[it.PIC]
			if !ok {
				l = &PICLoad{PIC: it.PIC}
				loads[it.PIC] = l
			}
			l.Total++
			if it.Status == domain.StatusDone {
				l.Done++
			}
			picWeight[it.PIC] += it.Status.Weight()

			cs, ok := catStat[it.Category]
			if !ok {
				cs = &CategoryStat{Category: it.Category}
				catStat[it.Category] = cs
			}
			cs.Total++
			if it.Status == domain.StatusDone {
				cs.Done++
			}
		}
	}
	if len(projects) > 0 {
		sum.AvgProgress = int(math.Round(progressSum / float64(len(projects))))
	}
	for pic, l := range loads {
		if l.Total > 0 {
			l.Progress = int(math.Round(picWeight[pic] / float64(l.Total) * 100))
		}
	}
	for _, pic := range picOrder {
		if l, ok := loads[pic]; ok {
			sum.PICs = append(sum.PICs, *l)
		}
	}
	for _, cat := range domain.CategoryOrder {
		if cs, ok := catStat[cat]; ok {
			sum.Categories = append(sum.Categories, *cs)
		}
	}

	for _, a := range s.Alerts() {
		switch a.Sev {
		case RagRed:
			sum.Alerts.Red++
		case RagAmber:
			sum.Alerts.Amber++
		default:
			sum.Alerts.Green++
		}
	}
	return sum
}
