// Package domain holds the core types of the Legal & Perizinan (legal / permit)
// module: the people who sign in, the projects, and the legal deliverable tree
// (Category -> Group -> Item) that each project expands into. Every leaf item is
// owned by a PIC (person in charge) and carries a lifecycle status.
//
// The model mirrors the Perencanaan module's Project -> deliverable-tree ->
// status idea, but for legal / permit work rather than design deliverables. See
// template.go for the concrete legal deliverable tree (all documented as
// business ASSUMPTIONS the department can refine).
package domain

// User is a dashboard operator who can sign in. The password material is never
// serialised to JSON.
type User struct {
	Username     string `json:"username"`
	Name         string `json:"name"`
	Role         string `json:"role"` // one of the Role* constants
	Salt         []byte `json:"-"`
	PasswordHash []byte `json:"-"`
}

// Roles in the Legal & Perizinan department. These match the SSO department code
// `legalpermit` (roles kadep / legal_permit) seeded in the central auth service.
const (
	RoleCEO         = "ceo"          // full overview, may do anything
	RoleKadep       = "kadep"        // Kepala Departemen Legal, manages projects & assignments
	RoleLegalPermit = "legal_permit" // staff PIC handling legal / permit items
)

// TaskStatus is the lifecycle state of a single legal deliverable (item).
type TaskStatus string

const (
	StatusTodo     TaskStatus = "todo"     // belum dikerjakan
	StatusProgress TaskStatus = "progress" // sedang diurus
	StatusReview   TaskStatus = "review"   // menunggu persetujuan kadep
	StatusDone     TaskStatus = "done"     // selesai / terbit
)

// Weight of a status when rolling progress up to a percentage.
func (s TaskStatus) Weight() float64 {
	switch s {
	case StatusProgress:
		return 0.34
	case StatusReview:
		return 0.75
	case StatusDone:
		return 1
	default:
		return 0
	}
}

// Item is a per-project instance of a legal deliverable in the permit tree.
//
//	Category -> Group -> Item (leaf, owned by one PIC)
//
// Review flow: the PIC moves an item to Review (optionally recording a document
// reference number); the head of department (Kadep) then approves it (-> Done,
// recording ApprovedBy/At) or rejects it (-> back to Progress).
type Item struct {
	ID         string     `json:"id"`        // stable slug, unique within a project
	Category   string     `json:"category"`  // top-level, e.g. "Legalitas Lahan"
	Group      string     `json:"group"`     // mid-level grouping (same as category by default)
	Name       string     `json:"name"`      // leaf deliverable name, e.g. "IMB/PBG"
	PIC        string     `json:"pic"`       // username of the responsible staff
	Status     TaskStatus `json:"status"`    //
	RefNo      string     `json:"refNo,omitempty"`      // optional document/permit reference number
	Note       string     `json:"note,omitempty"`       // optional free-text note
	UpdatedAt  string     `json:"updatedAt"`            // RFC3339 of last status change ("" if never)
	ApprovedBy string     `json:"approvedBy,omitempty"` // Kadep username (when approved)
	ApprovedAt string     `json:"approvedAt,omitempty"` // RFC3339 (when approved)
}

// Project is a development project carrying the full legal deliverable tree.
type Project struct {
	ID     string `json:"id"`
	No     int    `json:"no"`
	GP     string `json:"gp"`
	Name   string `json:"name"`
	Lokasi string `json:"lokasi"`
	Luas   string `json:"luas"`
	Units  int    `json:"units"`
	Types  int    `json:"types"`
	Items  []Item `json:"items"`
}
