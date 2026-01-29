package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/gargulitaaa/finance-analyzer/internal/domain"
	ierrs "github.com/gargulitaaa/finance-analyzer/internal/errors"
	"github.com/gargulitaaa/finance-analyzer/internal/service"
	"github.com/gargulitaaa/finance-analyzer/internal/transport/http/middleware"
)

type UserHandler struct {
	Users *service.UserService
}

type updateRoleReq struct {
	Role domain.Role `json:"role"`
}

func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	requester, ok := middleware.UserFromContext(r.Context())
	if !ok {
		middleware.WriteError(w, ierrs.New(ierrs.KindUnauth, "UNAUTH", "unauthorized", nil))
		return
	}
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]any{"code": "BAD_ID", "message": "invalid id"})
		return
	}
	user, err := h.Users.GetByID(r.Context(), requester, id)
	if err != nil {
		middleware.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(user)
}

func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	requester, ok := middleware.UserFromContext(r.Context())
	if !ok {
		middleware.WriteError(w, ierrs.New(ierrs.KindUnauth, "UNAUTH", "unauthorized", nil))
		return
	}
	limit := parseIntQuery(r, "limit", 20)
	offset := parseIntQuery(r, "offset", 0)
	users, total, err := h.Users.List(r.Context(), requester, limit, offset)
	if err != nil {
		middleware.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(ListResponse[domain.User]{Items: users, Total: total, Limit: limit, Offset: offset})
}

func (h *UserHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	requester, ok := middleware.UserFromContext(r.Context())
	if !ok {
		middleware.WriteError(w, ierrs.New(ierrs.KindUnauth, "UNAUTH", "unauthorized", nil))
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]any{"code": "BAD_ID", "message": "invalid id"})
		return
	}
	var req updateRoleReq
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := h.Users.UpdateRole(r.Context(), requester, id, req.Role); err != nil {
		middleware.WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusOK)
}
