// Package repository holds the in-memory legal / permit store. The project
// master list is seeded from projects.json (the department's real portfolio);
// every project is expanded into the legal deliverable tree. User accounts for
// authentication live here too. The store is mutable and guarded by a mutex.
package repository

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
	"sync"

	"greenpark/legalpermit/internal/domain"
)

// projectsSeed is the embedded master project list (no, gp, name, lokasi, ...).
//
//go:embed projects.json
var projectsSeed []byte

// masterProject mirrors one row of projects.json.
type masterProject struct {
	No     int    `json:"no"`
	GP     string `json:"gp"`
	Name   string `json:"name"`
	Lokasi string `json:"lokasi"`
	Luas   string `json:"luas"`
	Units  int    `json:"units"`
	Types  int    `json:"types"`
}

// Memory is the in-memory store.
type Memory struct {
	mu       sync.RWMutex
	users    map[string]domain.User
	projects map[string]*domain.Project // keyed by project ID
	nextNo   int // next project number for additions
	seqItem  int // monotonic counter for dynamically added item IDs
}

// NewMemory builds the store, seeding users and the project portfolio (each
// expanded into the legal deliverable tree).
func NewMemory() *Memory {
	m := &Memory{
		users:    seedUsers(),
		projects: map[string]*domain.Project{},
	}
	m.seedProjects()
	return m
}

// ResetProses clears only the dynamic PROCESS data: every item status returns
// to "todo" (and its review metadata is cleared). The MASTER data — the project
// list (including any project added manually) and the deliverable structure — is
// preserved. Backs the "Reset Proses" admin action.
func (m *Memory) ResetProses() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, p := range m.projects {
		for i := range p.Items {
			p.Items[i].Status = domain.StatusTodo
			p.Items[i].UpdatedAt = ""
			p.Items[i].RefNo = ""
			p.Items[i].Note = ""
			p.Items[i].ApprovedBy = ""
			p.Items[i].ApprovedAt = ""
		}
	}
}

// ResetMaster rebuilds the MASTER portfolio back to the seeded projects with
// fresh (all-todo) deliverable trees: every manually added project is dropped
// and all process data is cleared too. Seeded user accounts are kept. Backs the
// "Reset Master" admin action.
func (m *Memory) ResetMaster() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.projects = map[string]*domain.Project{}
	m.nextNo = 0
	m.seedProjects()
}

// MutateItem applies fn to an item in place under the lock. Returns whether the
// item was found. Used for status, approval and rejection transitions.
func (m *Memory) MutateItem(projectID, itemID string, fn func(*domain.Item)) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.projects[projectID]
	if !ok {
		return false
	}
	for i := range p.Items {
		if p.Items[i].ID == itemID {
			fn(&p.Items[i])
			return true
		}
	}
	return false
}

func (m *Memory) seedProjects() {
	var rows []masterProject
	if err := json.Unmarshal(projectsSeed, &rows); err != nil {
		panic("seed projects: " + err.Error())
	}
	for _, r := range rows {
		id := fmt.Sprintf("gp-%03d", r.No)
		m.projects[id] = &domain.Project{
			ID:     id,
			No:     r.No,
			GP:     r.GP,
			Name:   r.Name,
			Lokasi: r.Lokasi,
			Luas:   r.Luas,
			Units:  r.Units,
			Types:  r.Types,
			Items:  domain.NewItemTree(),
		}
		if r.No >= m.nextNo {
			m.nextNo = r.No + 1
		}
	}
}

/* ---- Users ------------------------------------------------------------- */

// UserByUsername looks up an account for authentication.
func (m *Memory) UserByUsername(username string) (domain.User, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	u, ok := m.users[username]
	return u, ok
}

// Users returns every account, sorted by role precedence then name. The
// password material is omitted from the JSON-serialised copies.
func (m *Memory) Users() []domain.User {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]domain.User, 0, len(m.users))
	for _, u := range m.users {
		out = append(out, u)
	}
	sort.Slice(out, func(i, j int) bool {
		if ri, rj := roleRank(out[i].Role), roleRank(out[j].Role); ri != rj {
			return ri < rj
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func roleRank(role string) int {
	switch role {
	case domain.RoleCEO:
		return 0
	case domain.RoleKadep:
		return 1
	case domain.RoleLegalPermit:
		return 2
	default:
		return 3
	}
}

// AddUser inserts an account. Returns false if the username already exists.
func (m *Memory) AddUser(u domain.User) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.users[u.Username]; exists {
		return false
	}
	m.users[u.Username] = u
	return true
}

// DeleteUser removes an account by username. Returns false if it did not exist.
func (m *Memory) DeleteUser(username string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.users[username]; !ok {
		return false
	}
	delete(m.users, username)
	return true
}

/* ---- Projects ---------------------------------------------------------- */

// Projects returns all projects as copies, sorted by number.
func (m *Memory) Projects() []domain.Project {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]domain.Project, 0, len(m.projects))
	for _, p := range m.projects {
		out = append(out, *p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].No < out[j].No })
	return out
}

// Project returns a copy of one project.
func (m *Memory) Project(id string) (domain.Project, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.projects[id]
	if !ok {
		return domain.Project{}, false
	}
	return *p, true
}

// AddProject creates a new project with a fresh legal deliverable tree.
func (m *Memory) AddProject(gp, name, lokasi, luas string, units, types int) domain.Project {
	m.mu.Lock()
	defer m.mu.Unlock()
	no := m.nextNo
	m.nextNo++
	id := fmt.Sprintf("gp-%03d", no)
	p := &domain.Project{
		ID:     id,
		No:     no,
		GP:     gp,
		Name:   name,
		Lokasi: lokasi,
		Luas:   luas,
		Units:  units,
		Types:  types,
		Items:  domain.NewItemTree(),
	}
	m.projects[id] = p
	return *p
}

// AddItem appends a new legal deliverable to a project (dynamic structure
// editing) and returns it. The ID is generated to be unique within the store.
func (m *Memory) AddItem(projectID string, it domain.Item) (domain.Item, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.projects[projectID]
	if !ok {
		return domain.Item{}, false
	}
	m.seqItem++
	it.ID = fmt.Sprintf("item-%d", m.seqItem)
	it.Status = domain.StatusTodo
	p.Items = append(p.Items, it)
	return it, true
}

// RemoveItem deletes an item from a project.
func (m *Memory) RemoveItem(projectID, itemID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.projects[projectID]
	if !ok {
		return false
	}
	for i := range p.Items {
		if p.Items[i].ID == itemID {
			p.Items = append(p.Items[:i], p.Items[i+1:]...)
			return true
		}
	}
	return false
}

// UpdateItemMeta reassigns an item's PIC (structure edit, distinct from status).
func (m *Memory) UpdateItemMeta(projectID, itemID, pic string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.projects[projectID]
	if !ok {
		return false
	}
	for i := range p.Items {
		if p.Items[i].ID == itemID {
			p.Items[i].PIC = pic
			return true
		}
	}
	return false
}

/* ---- Snapshot persistence (used by the Postgres-backed store) ---------- */

// userSnap carries the password material that domain.User omits from JSON, so a
// snapshot can round-trip accounts (including runtime-added PICs).
type userSnap struct {
	Username     string `json:"username"`
	Name         string `json:"name"`
	Role         string `json:"role"`
	Salt         []byte `json:"salt"`
	PasswordHash []byte `json:"passwordHash"`
}

type stateSnap struct {
	Users    []userSnap                 `json:"users"`
	Projects map[string]*domain.Project `json:"projects"`
	NextNo   int                        `json:"nextNo"`
	SeqItem  int                        `json:"seqItem"`
}

// SnapshotJSON serialises the entire store (including password material) for
// durable persistence. Safe for concurrent use.
func (m *Memory) SnapshotJSON() ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s := stateSnap{
		Projects: m.projects,
		NextNo:   m.nextNo,
		SeqItem:  m.seqItem,
	}
	for _, u := range m.users {
		s.Users = append(s.Users, userSnap{u.Username, u.Name, u.Role, u.Salt, u.PasswordHash})
	}
	return json.Marshal(s)
}

// LoadJSON replaces the store contents from a snapshot produced by SnapshotJSON.
func (m *Memory) LoadJSON(data []byte) error {
	var s stateSnap
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.users = map[string]domain.User{}
	for _, u := range s.Users {
		m.users[u.Username] = domain.User{Username: u.Username, Name: u.Name, Role: u.Role, Salt: u.Salt, PasswordHash: u.PasswordHash}
	}
	m.projects = s.Projects
	if m.projects == nil {
		m.projects = map[string]*domain.Project{}
	}
	m.nextNo, m.seqItem = s.NextNo, s.SeqItem
	return nil
}
