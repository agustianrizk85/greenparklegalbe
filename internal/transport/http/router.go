package http

import "net/http"

// NewRouter wires routes and applies global + per-scope middleware.
//
// Public routes:   GET /api/health, POST /api/auth/login, GET /api/ws.
// Everything else requires a valid bearer token (requireAuth).
func NewRouter(h *Handler, allowOrigin string) http.Handler {
	mux := http.NewServeMux()

	// --- Public ---
	mux.HandleFunc("GET /api/health", h.health)
	mux.HandleFunc("POST /api/auth/login", h.login)
	// Realtime push: validates its own ?token= (browsers can't set WS headers).
	mux.HandleFunc("GET /api/ws", h.ws)

	// --- Protected ---
	authed := http.NewServeMux()
	authed.HandleFunc("GET /api/auth/me", h.me)
	authed.HandleFunc("POST /api/auth/logout", h.logout)

	// Portfolio overview.
	authed.HandleFunc("GET /api/summary", h.summary)

	// Projects + legal deliverable tree.
	authed.HandleFunc("GET /api/projects", h.listProjects)
	authed.HandleFunc("POST /api/projects", h.addProject)
	authed.HandleFunc("GET /api/projects/{id}", h.getProject)

	// Item status lifecycle (todo -> progress -> review -> done).
	authed.HandleFunc("PATCH /api/projects/{id}/items/{itemId}", h.updateItem)
	authed.HandleFunc("POST /api/projects/{id}/items/{itemId}/approve", h.approveItem)
	authed.HandleFunc("POST /api/projects/{id}/items/{itemId}/reject", h.rejectItem)

	// Dynamic deliverable structure editing (CEO/Kadep): add, remove, reassign.
	authed.HandleFunc("POST /api/projects/{id}/items", h.addItem)
	authed.HandleFunc("DELETE /api/projects/{id}/items/{itemId}", h.removeItem)
	authed.HandleFunc("PATCH /api/projects/{id}/items/{itemId}/assign", h.reassignItem)

	// Item assignment by PIC.
	authed.HandleFunc("GET /api/my-items", h.myItems)

	// Attention signals per project.
	authed.HandleFunc("GET /api/alerts", h.alerts)

	// Department roster / staff workload.
	authed.HandleFunc("GET /api/staff", h.staff)

	// Dynamic PIC account management (CEO / Kadep): list, create, delete.
	authed.HandleFunc("GET /api/users", h.listUsers)
	authed.HandleFunc("POST /api/users", h.createUser)
	authed.HandleFunc("DELETE /api/users/{username}", h.deleteUser)

	// Master reference data (projects, deliverable template, accounts).
	authed.HandleFunc("GET /api/master", h.master)

	// Admin (CEO & Kadep only): seed sample data, reset process only, or rebuild master.
	authed.HandleFunc("POST /api/admin/seed", h.seedDemo)
	authed.HandleFunc("POST /api/admin/reset-proses", h.resetProses)
	authed.HandleFunc("POST /api/admin/reset-master", h.resetMaster)

	// Mount the protected mux behind auth, then bump the realtime revision on
	// every successful write so all connected dashboards refresh instantly.
	mux.Handle("/api/", requireAuth(h.resolveUser)(bumpOnWrite(h.hub)(authed)))

	return chain(mux, logger, cors(allowOrigin))
}
