package http

import (
	"net/http"

	"greenpark/legalpermit/internal/domain"
	"greenpark/legalpermit/internal/service"
)

// Handler holds the dependencies for the HTTP handlers.
type Handler struct {
	svc *service.Service
	hub *wsHub
}

// NewHandler creates a Handler bound to the given service.
func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc, hub: newWSHub()}
}

/* ---- Health ------------------------------------------------------------ */

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "legalpermit"})
}

/* ---- Auth -------------------------------------------------------------- */

type loginRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"` // alias — the unified dashboard bridges permit with {email}
	Password string `json:"password"`
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var in loginRequest
	if !decodeJSON(w, r, &in) {
		return
	}
	id := in.Username
	if id == "" {
		id = in.Email
	}
	token, user, err := h.svc.Login(id, in.Password)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": token, "user": user})
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	h.svc.Logout(bearerToken(r))
	w.WriteHeader(http.StatusNoContent)
}

// resolveUser is passed to the auth middleware.
func (h *Handler) resolveUser(token string) (domain.User, bool) {
	return h.svc.UserByToken(token)
}

/* ---- Summary ----------------------------------------------------------- */

func (h *Handler) summary(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.svc.Summary())
}

/* ---- Projects ---------------------------------------------------------- */

func (h *Handler) listProjects(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.svc.Projects())
}

func (h *Handler) getProject(w http.ResponseWriter, r *http.Request) {
	detail, err := h.svc.Project(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (h *Handler) addProject(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r.Context())
	var in service.AddProjectInput
	if !decodeJSON(w, r, &in) {
		return
	}
	detail, err := h.svc.AddProject(user.Role, in)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, detail)
}

/* ---- Items: status, review, approve/reject, structure ------------------ */

func (h *Handler) updateItem(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r.Context())
	var in service.UpdateItemInput
	if !decodeJSON(w, r, &in) {
		return
	}
	detail, err := h.svc.UpdateItem(user, r.PathValue("id"), r.PathValue("itemId"), in)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (h *Handler) approveItem(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r.Context())
	detail, err := h.svc.ApproveItem(user, r.PathValue("id"), r.PathValue("itemId"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (h *Handler) rejectItem(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r.Context())
	detail, err := h.svc.RejectItem(user, r.PathValue("id"), r.PathValue("itemId"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (h *Handler) addItem(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r.Context())
	var in service.AddItemInput
	if !decodeJSON(w, r, &in) {
		return
	}
	detail, err := h.svc.AddItem(user.Role, r.PathValue("id"), in)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, detail)
}

func (h *Handler) removeItem(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r.Context())
	detail, err := h.svc.RemoveItem(user.Role, r.PathValue("id"), r.PathValue("itemId"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (h *Handler) reassignItem(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r.Context())
	var in service.ReassignItemInput
	if !decodeJSON(w, r, &in) {
		return
	}
	detail, err := h.svc.ReassignItem(user.Role, r.PathValue("id"), r.PathValue("itemId"), in)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

/* ---- Item assignment (by PIC) ------------------------------------------ */

// myItems returns the authenticated user's assigned items, or — for a manager
// passing ?pic=<username> — that staff member's items.
func (h *Handler) myItems(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r.Context())
	pic := r.URL.Query().Get("pic")
	if pic == "" {
		pic = user.Username
	}
	writeJSON(w, http.StatusOK, h.svc.ItemsForPIC(pic))
}

/* ---- Alerts ------------------------------------------------------------ */

func (h *Handler) alerts(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.svc.Alerts())
}

/* ---- Staff / team ------------------------------------------------------ */

func (h *Handler) staff(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.svc.Staff())
}

/* ---- Accounts (dynamic PIC management, CEO/Kadep) ---------------------- */

func (h *Handler) listUsers(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r.Context())
	accounts, err := h.svc.Accounts(user.Role)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, accounts)
}

func (h *Handler) createUser(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r.Context())
	var in service.CreateUserInput
	if !decodeJSON(w, r, &in) {
		return
	}
	acc, err := h.svc.CreateUser(user.Role, in)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, acc)
}

func (h *Handler) deleteUser(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r.Context())
	if err := h.svc.DeleteUser(user.Role, r.PathValue("username")); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"deleted": r.PathValue("username")})
}

/* ---- Master reference data --------------------------------------------- */

func (h *Handler) master(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.svc.Master())
}

/* ---- Admin: seed demo / reset process / reset master ------------------- */

func (h *Handler) seedDemo(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r.Context())
	if err := h.svc.SeedDemo(user.Role); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "seeded"})
}

func (h *Handler) resetProses(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r.Context())
	if err := h.svc.ResetProses(user.Role); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "reset-proses"})
}

func (h *Handler) resetMaster(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r.Context())
	if err := h.svc.ResetMaster(user.Role); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "reset-master"})
}
