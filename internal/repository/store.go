package repository

import "greenpark/legalpermit/internal/domain"

// Store is the persistence contract the service depends on. Both the in-memory
// *Memory and the Postgres-backed *Persistent satisfy it, so the storage backend
// is chosen at wiring time (env-driven) without touching business logic.
type Store interface {
	// Users.
	UserByUsername(username string) (domain.User, bool)
	Users() []domain.User
	AddUser(u domain.User) bool
	DeleteUser(username string) bool

	// Projects & legal deliverable items.
	Projects() []domain.Project
	Project(id string) (domain.Project, bool)
	AddProject(gp, name, lokasi, luas string, units, types int) domain.Project
	AddItem(projectID string, it domain.Item) (domain.Item, bool)
	RemoveItem(projectID, itemID string) bool
	UpdateItemMeta(projectID, itemID, pic string) bool
	MutateItem(projectID, itemID string, fn func(*domain.Item)) bool

	// Admin resets.
	ResetProses()
	ResetMaster()
}
