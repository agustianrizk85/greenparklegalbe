package service

// Alert is a per-project attention signal for the dashboard. Unlike the
// Perencanaan module (which had SLA-dated gambar-kerja alerts), legal / permit
// work here has no per-item deadline model yet, so alerts are derived from
// portfolio progress: a project with no completed legal items is flagged red,
// a partially-complete project amber, and a fully-complete project green.
//
// This is a documented ASSUMPTION — once the department defines real permit
// deadlines (e.g. IMB/PBG target dates), this can become date-driven like the
// planning module's SLA alerts.
type Alert struct {
	ProjectID   string `json:"projectId"`
	ProjectName string `json:"projectName"`
	GP          string `json:"gp"`
	Progress    int    `json:"progress"`
	Done        int    `json:"done"`
	Total       int    `json:"total"`
	Message     string `json:"message"`
	Sev         Rag    `json:"sev"`
}

// Alerts returns one signal per project, ordered by severity (red first).
func (s *Service) Alerts() []Alert {
	reds, ambers, greens := []Alert{}, []Alert{}, []Alert{}
	for _, p := range s.repo.Projects() {
		r := rollupProject(p, false)
		a := Alert{
			ProjectID: p.ID, ProjectName: p.Name, GP: p.GP,
			Progress: r.Progress, Done: r.Done, Total: r.Total,
		}
		switch {
		case r.Done == 0:
			a.Sev = RagRed
			a.Message = "Belum ada dokumen legal yang selesai"
			reds = append(reds, a)
		case r.Progress >= 100:
			a.Sev = RagGreen
			a.Message = "Seluruh dokumen legal selesai"
			greens = append(greens, a)
		default:
			a.Sev = RagAmber
			a.Message = "Sebagian dokumen legal masih dalam proses"
			ambers = append(ambers, a)
		}
	}
	out := make([]Alert, 0, len(reds)+len(ambers)+len(greens))
	out = append(out, reds...)
	out = append(out, ambers...)
	out = append(out, greens...)
	return out
}
