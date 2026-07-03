// Package service holds the business logic of the Legal & Perizinan module: the
// project legal deliverable tree, item assignment to legal / permit staff, the
// todo -> progress -> review -> done lifecycle with Kadep approve / reject, plus
// portfolio rollups and authentication.
package service

import (
	"errors"
	"strings"
	"time"

	"greenpark/legalpermit/internal/auth"
	"greenpark/legalpermit/internal/domain"
	"greenpark/legalpermit/internal/repository"
)

// Sentinel errors mapped to HTTP status codes by the transport layer.
var (
	ErrNotFound           = errors.New("resource not found")
	ErrValidation         = errors.New("validation failed")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrForbidden          = errors.New("not permitted")
)

// Service exposes the legal / permit use-cases plus authentication.
type Service struct {
	repo     repository.Store
	sessions *auth.SessionStore
	now      func() time.Time // injectable clock (defaults to time.Now)
}

// New builds a Service from the store and session manager. repo may be the
// in-memory store or the Postgres-backed one — both satisfy repository.Store.
func New(repo repository.Store, sessions *auth.SessionStore) *Service {
	return &Service{repo: repo, sessions: sessions, now: time.Now}
}

/* ---- Auth -------------------------------------------------------------- */

// Login verifies credentials and issues a bearer token.
func (s *Service) Login(username, password string) (string, domain.User, error) {
	u, ok := s.repo.UserByUsername(username)
	if !ok || !auth.Verify(password, u.PasswordHash, u.Salt) {
		return "", domain.User{}, ErrInvalidCredentials
	}
	token, err := s.sessions.Issue(u.Username)
	if err != nil {
		return "", domain.User{}, err
	}
	return token, u, nil
}

// UserByToken resolves the user behind a valid session token.
func (s *Service) UserByToken(token string) (domain.User, bool) {
	username, ok := s.sessions.Resolve(token)
	if !ok {
		return domain.User{}, false
	}
	return s.repo.UserByUsername(username)
}

// Logout revokes a session token.
func (s *Service) Logout(token string) { s.sessions.Revoke(token) }

// canManage reports whether a role may add projects or edit any item.
func canManage(role string) bool {
	return role == domain.RoleCEO || role == domain.RoleKadep
}

// canApprove reports whether a role may approve / reject a review (Kadep or CEO).
func canApprove(role string) bool {
	return role == domain.RoleKadep || role == domain.RoleCEO
}

/* ---- Projects ---------------------------------------------------------- */

// Projects returns the portfolio as rollup summaries (no item detail).
func (s *Service) Projects() []ProjectRollup {
	projects := s.repo.Projects()
	out := make([]ProjectRollup, len(projects))
	for i, p := range projects {
		out[i] = rollupProject(p, false)
	}
	return out
}

// Project returns one project's full legal deliverable tree with rollups.
func (s *Service) Project(id string) (ProjectDetail, error) {
	p, ok := s.repo.Project(id)
	if !ok {
		return ProjectDetail{}, ErrNotFound
	}
	return ProjectDetail{
		ProjectRollup: rollupProject(p, true),
		Items:         p.Items,
	}, nil
}

// AddProjectInput carries the fields required to register a new project. The
// legal deliverable tree is instantiated from the standard template.
type AddProjectInput struct {
	GP     string `json:"gp"`
	Name   string `json:"name"`
	Lokasi string `json:"lokasi"`
	Luas   string `json:"luas"`
	Units  int    `json:"units"`
	Types  int    `json:"types"`
}

// AddProject registers a new project. Only CEO / Kadep may add projects.
func (s *Service) AddProject(role string, in AddProjectInput) (ProjectDetail, error) {
	if !canManage(role) {
		return ProjectDetail{}, ErrForbidden
	}
	if strings.TrimSpace(in.Name) == "" {
		return ProjectDetail{}, ErrValidation
	}
	gp := strings.TrimSpace(in.GP)
	if gp == "" {
		gp = "GP"
	}
	p := s.repo.AddProject(gp, strings.TrimSpace(in.Name), strings.TrimSpace(in.Lokasi),
		strings.TrimSpace(in.Luas), in.Units, in.Types)
	return ProjectDetail{ProjectRollup: rollupProject(p, true), Items: p.Items}, nil
}

// AddItemInput is a new legal deliverable added to a project's tree.
type AddItemInput struct {
	Category string `json:"category"`
	Group    string `json:"group"`
	Name     string `json:"name"`
	PIC      string `json:"pic"`
}

// AddItem adds a deliverable to a project (dynamic structure editing). Only
// CEO / Kadep may edit structure.
func (s *Service) AddItem(role, projectID string, in AddItemInput) (ProjectDetail, error) {
	if !canManage(role) {
		return ProjectDetail{}, ErrForbidden
	}
	category := strings.TrimSpace(in.Category)
	name := strings.TrimSpace(in.Name)
	if name == "" || category == "" {
		return ProjectDetail{}, ErrValidation
	}
	group := strings.TrimSpace(in.Group)
	if group == "" {
		group = category // default the mid-level grouping to the category
	}
	if !s.validPIC(in.PIC) {
		return ProjectDetail{}, ErrValidation
	}
	_, ok := s.repo.AddItem(projectID, domain.Item{
		Category: category, Group: group, Name: name, PIC: in.PIC,
	})
	if !ok {
		return ProjectDetail{}, ErrNotFound
	}
	return s.Project(projectID)
}

// RemoveItem deletes a deliverable from a project. Only CEO / Kadep.
func (s *Service) RemoveItem(role, projectID, itemID string) (ProjectDetail, error) {
	if !canManage(role) {
		return ProjectDetail{}, ErrForbidden
	}
	if !s.repo.RemoveItem(projectID, itemID) {
		return ProjectDetail{}, ErrNotFound
	}
	return s.Project(projectID)
}

// ReassignItemInput changes an item's PIC.
type ReassignItemInput struct {
	PIC string `json:"pic"`
}

// ReassignItem changes who owns an item (dynamic assignment). Only CEO / Kadep.
func (s *Service) ReassignItem(role, projectID, itemID string, in ReassignItemInput) (ProjectDetail, error) {
	if !canManage(role) {
		return ProjectDetail{}, ErrForbidden
	}
	if !s.validPIC(in.PIC) {
		return ProjectDetail{}, ErrValidation
	}
	if !s.repo.UpdateItemMeta(projectID, itemID, in.PIC) {
		return ProjectDetail{}, ErrNotFound
	}
	return s.Project(projectID)
}

/* ---- Item lifecycle: status, review, approve/reject -------------------- */

// itemPIC finds the owning PIC of an item (and whether the item exists).
func (s *Service) itemPIC(projectID, itemID string) (string, bool) {
	p, ok := s.repo.Project(projectID)
	if !ok {
		return "", false
	}
	for _, it := range p.Items {
		if it.ID == itemID {
			return it.PIC, true
		}
	}
	return "", false
}

// UpdateItemInput changes an item's status and optionally its reference number
// and note (recorded when a permit / document is obtained).
type UpdateItemInput struct {
	Status domain.TaskStatus `json:"status"`
	RefNo  string            `json:"refNo"`
	Note   string            `json:"note"`
}

// UpdateItem changes an item's status (and optional refNo / note). Permitted for
// CEO / Kadep, or the staff (PIC) who owns the item. Moving to "done" directly is
// allowed only for a manager; staff should route through Review for approval.
func (s *Service) UpdateItem(actor domain.User, projectID, itemID string, in UpdateItemInput) (ProjectDetail, error) {
	if !validStatus(in.Status) {
		return ProjectDetail{}, ErrValidation
	}
	pic, ok := s.itemPIC(projectID, itemID)
	if !ok {
		return ProjectDetail{}, ErrNotFound
	}
	if !canManage(actor.Role) && actor.Username != pic {
		return ProjectDetail{}, ErrForbidden
	}
	// Staff cannot self-complete an item; completion goes through Kadep approval.
	if in.Status == domain.StatusDone && !canApprove(actor.Role) {
		return ProjectDetail{}, ErrForbidden
	}
	ok = s.repo.MutateItem(projectID, itemID, func(it *domain.Item) {
		it.Status = in.Status
		if strings.TrimSpace(in.RefNo) != "" {
			it.RefNo = strings.TrimSpace(in.RefNo)
		}
		if strings.TrimSpace(in.Note) != "" {
			it.Note = strings.TrimSpace(in.Note)
		}
		// Leaving Review / Done clears any prior approval.
		if in.Status != domain.StatusDone {
			it.ApprovedBy, it.ApprovedAt = "", ""
		}
		it.UpdatedAt = s.now().Format(time.RFC3339)
	})
	if !ok {
		return ProjectDetail{}, ErrNotFound
	}
	return s.Project(projectID)
}

// ApproveItem approves an item currently in Review, completing it (Done). Only
// Kadep / CEO. The item must be in the Review state.
func (s *Service) ApproveItem(actor domain.User, projectID, itemID string) (ProjectDetail, error) {
	if !canApprove(actor.Role) {
		return ProjectDetail{}, ErrForbidden
	}
	var inReview bool
	ok := s.repo.MutateItem(projectID, itemID, func(it *domain.Item) {
		if it.Status != domain.StatusReview {
			return
		}
		inReview = true
		it.Status = domain.StatusDone
		it.ApprovedBy = actor.Username
		it.ApprovedAt = s.now().Format(time.RFC3339)
		it.UpdatedAt = it.ApprovedAt
	})
	if !ok {
		return ProjectDetail{}, ErrNotFound
	}
	if !inReview {
		return ProjectDetail{}, ErrValidation
	}
	return s.Project(projectID)
}

// RejectItem sends an item's review back to Progress (revision needed). Only
// Kadep / CEO.
func (s *Service) RejectItem(actor domain.User, projectID, itemID string) (ProjectDetail, error) {
	if !canApprove(actor.Role) {
		return ProjectDetail{}, ErrForbidden
	}
	ok := s.repo.MutateItem(projectID, itemID, func(it *domain.Item) {
		it.Status = domain.StatusProgress
		it.ApprovedBy, it.ApprovedAt = "", ""
		it.UpdatedAt = s.now().Format(time.RFC3339)
	})
	if !ok {
		return ProjectDetail{}, ErrNotFound
	}
	return s.Project(projectID)
}

// validPIC reports whether the username is a known account.
func (s *Service) validPIC(username string) bool {
	_, ok := s.repo.UserByUsername(username)
	return ok
}

func validStatus(st domain.TaskStatus) bool {
	switch st {
	case domain.StatusTodo, domain.StatusProgress, domain.StatusReview, domain.StatusDone:
		return true
	}
	return false
}

/* ---- Item assignment (by PIC account) ---------------------------------- */

// ItemsForPIC returns every item assigned to the given PIC across all projects,
// each annotated with its project. Backs the "Tugas Saya" view.
func (s *Service) ItemsForPIC(pic string) []AssignedItem {
	out := []AssignedItem{}
	for _, p := range s.repo.Projects() {
		for _, it := range p.Items {
			if it.PIC == pic {
				out = append(out, AssignedItem{
					ProjectID: p.ID, ProjectName: p.Name, GP: p.GP, Item: it,
				})
			}
		}
	}
	return out
}
