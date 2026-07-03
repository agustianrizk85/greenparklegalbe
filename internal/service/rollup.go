package service

import (
	"math"

	"greenpark/legalpermit/internal/domain"
)

// Rag is a traffic-light status used across the dashboard.
type Rag string

const (
	RagGreen Rag = "green"
	RagAmber Rag = "amber"
	RagRed   Rag = "red"
	RagGrey  Rag = "grey"
)

// GroupRollup is the progress of one mid-level grouping.
type GroupRollup struct {
	Group    string `json:"group"`
	Progress int    `json:"progress"` // 0-100
	Done     int    `json:"done"`
	Total    int    `json:"total"`
}

// CategoryRollup is the progress of one top-level category.
type CategoryRollup struct {
	Category string        `json:"category"`
	Progress int           `json:"progress"`
	Groups   []GroupRollup `json:"groups"`
}

// ProjectRollup is a project summary plus derived progress. Categories is only
// populated for the detail view.
type ProjectRollup struct {
	ID         string           `json:"id"`
	No         int              `json:"no"`
	GP         string           `json:"gp"`
	Name       string           `json:"name"`
	Lokasi     string           `json:"lokasi"`
	Luas       string           `json:"luas"`
	Units      int              `json:"units"`
	Types      int              `json:"types"`
	Progress   int              `json:"progress"` // 0-100, weighted by status
	Status     Rag              `json:"status"`
	Done       int              `json:"done"`  // items fully done
	Total      int              `json:"total"` // total items
	Categories []CategoryRollup `json:"categories,omitempty"`
}

// ProjectDetail is a project rollup with its full item list.
type ProjectDetail struct {
	ProjectRollup
	Items []domain.Item `json:"items"`
}

// AssignedItem is an item annotated with its owning project (for the PIC view).
type AssignedItem struct {
	ProjectID   string `json:"projectId"`
	ProjectName string `json:"projectName"`
	GP          string `json:"gp"`
	domain.Item
}

// rollupProject computes progress for a project. When withCategories is true the
// per-category / per-group breakdown is included (detail view).
func rollupProject(p domain.Project, withCategories bool) ProjectRollup {
	r := ProjectRollup{
		ID: p.ID, No: p.No, GP: p.GP, Name: p.Name, Lokasi: p.Lokasi,
		Luas: p.Luas, Units: p.Units, Types: p.Types, Total: len(p.Items),
	}

	var weightSum float64
	for _, it := range p.Items {
		weightSum += it.Status.Weight()
		if it.Status == domain.StatusDone {
			r.Done++
		}
	}
	if r.Total > 0 {
		r.Progress = int(math.Round(weightSum / float64(r.Total) * 100))
	}
	r.Status = ragForProgress(r.Progress)

	if withCategories {
		r.Categories = categoryRollups(p.Items)
	}
	return r
}

// categoryRollups groups items by category then group, preserving the canonical
// category order and first-seen group order.
func categoryRollups(items []domain.Item) []CategoryRollup {
	type acc struct {
		weight float64
		done   int
		total  int
	}
	catGroups := map[string]map[string]*acc{} // category -> group -> acc
	groupOrder := map[string][]string{}       // category -> ordered group names

	for _, it := range items {
		g, ok := catGroups[it.Category]
		if !ok {
			g = map[string]*acc{}
			catGroups[it.Category] = g
		}
		a, ok := g[it.Group]
		if !ok {
			a = &acc{}
			g[it.Group] = a
			groupOrder[it.Category] = append(groupOrder[it.Category], it.Group)
		}
		a.weight += it.Status.Weight()
		a.total++
		if it.Status == domain.StatusDone {
			a.done++
		}
	}

	out := []CategoryRollup{}
	for _, cat := range domain.CategoryOrder {
		groups, ok := catGroups[cat]
		if !ok {
			continue
		}
		cr := CategoryRollup{Category: cat}
		var catWeight float64
		var catTotal int
		for _, gname := range groupOrder[cat] {
			a := groups[gname]
			prog := 0
			if a.total > 0 {
				prog = int(math.Round(a.weight / float64(a.total) * 100))
			}
			cr.Groups = append(cr.Groups, GroupRollup{
				Group: gname, Progress: prog, Done: a.done, Total: a.total,
			})
			catWeight += a.weight
			catTotal += a.total
		}
		if catTotal > 0 {
			cr.Progress = int(math.Round(catWeight / float64(catTotal) * 100))
		}
		out = append(out, cr)
	}
	return out
}

func ragForProgress(p int) Rag {
	switch {
	case p >= 100:
		return RagGreen
	case p <= 0:
		return RagGrey
	default:
		return RagAmber
	}
}
