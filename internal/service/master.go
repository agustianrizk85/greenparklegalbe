package service

import "greenpark/legalpermit/internal/domain"

// MasterProjectInfo is a project's MASTER identity only — no progress / status.
type MasterProjectInfo struct {
	ID     string `json:"id"`
	No     int    `json:"no"`
	GP     string `json:"gp"`
	Name   string `json:"name"`
	Lokasi string `json:"lokasi"`
	Luas   string `json:"luas"`
	Units  int    `json:"units"`
	Types  int    `json:"types"`
	Items  int    `json:"items"` // number of legal deliverables in the project tree
	Added  bool   `json:"added"` // true if added manually (beyond the seeded portfolio)
}

// AccountInfo is a user account's MASTER identity (no workload).
type AccountInfo struct {
	Username  string `json:"username"`
	Name      string `json:"name"`
	Role      string `json:"role"`
	RoleLabel string `json:"roleLabel"`
	IsPIC     bool   `json:"isPic"`
}

// MasterData bundles every piece of MASTER reference data behind the "Data
// Master" tab: the project portfolio identity, the fixed legal deliverable
// template, and the accounts / roles. None of this carries process state.
type MasterData struct {
	Projects  []MasterProjectInfo       `json:"projects"`
	Template  []domain.TemplateCategory `json:"template"`
	Accounts  []AccountInfo             `json:"accounts"`
	SeedCount int                       `json:"seedCount"` // number of seeded (built-in) projects
}

// seedProjectCount is the size of the built-in portfolio (projects.json). Used
// to flag manually added projects in the master view.
const seedProjectCount = 32

// Master returns all master reference data for the "Data Master" view.
func (s *Service) Master() MasterData {
	projects := s.repo.Projects()
	md := MasterData{
		Template:  domain.TemplateTree(),
		SeedCount: seedProjectCount,
	}
	for _, p := range projects {
		md.Projects = append(md.Projects, MasterProjectInfo{
			ID: p.ID, No: p.No, GP: p.GP, Name: p.Name, Lokasi: p.Lokasi,
			Luas: p.Luas, Units: p.Units, Types: p.Types, Items: len(p.Items),
			Added: p.No > seedProjectCount,
		})
	}
	for _, u := range s.repo.Users() {
		md.Accounts = append(md.Accounts, AccountInfo{
			Username: u.Username, Name: u.Name, Role: u.Role,
			RoleLabel: roleLabels[u.Role], IsPIC: u.Role == domain.RoleLegalPermit,
		})
	}
	return md
}
