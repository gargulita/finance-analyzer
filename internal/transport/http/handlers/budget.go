package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/gargulitaaa/finance-analyzer/internal/domain"
	ierrs "github.com/gargulitaaa/finance-analyzer/internal/errors"
	"github.com/gargulitaaa/finance-analyzer/internal/service"
	"github.com/gargulitaaa/finance-analyzer/internal/transport/http/middleware"
)

type BudgetHandler struct {
	Svc *service.BudgetService
}

type upsertBudgetReq struct {
	UserID     int64     `json:"user_id,omitempty"`
	Month      time.Time `json:"month"`
	Category   string    `json:"category"`
	LimitCents int64     `json:"limit_cents"`
	Currency   string    `json:"currency"`
}

func (h *BudgetHandler) Upsert(w http.ResponseWriter, r *http.Request) {
	reqUser, ok := middleware.UserFromContext(r.Context())
	if !ok {
		middleware.WriteError(w, ierrs.New(ierrs.KindUnauth, "UNAUTH", "unauthorized", nil))
		return
	}
	var req upsertBudgetReq
	if !decodeJSON(w, r, &req) {
		return
	}
	b := &domain.Budget{UserID: req.UserID, Month: req.Month, Category: req.Category, LimitCents: req.LimitCents, Currency: req.Currency}
	res, err := h.Svc.Upsert(r.Context(), reqUser, b)
	if err != nil {
		middleware.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(res)
}

func (h *BudgetHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	reqUser, ok := middleware.UserFromContext(r.Context())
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
	item, err := h.Svc.GetByID(r.Context(), reqUser, id)
	if err != nil {
		middleware.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(item)
}

func (h *BudgetHandler) List(w http.ResponseWriter, r *http.Request) {
	reqUser, ok := middleware.UserFromContext(r.Context())
	if !ok {
		middleware.WriteError(w, ierrs.New(ierrs.KindUnauth, "UNAUTH", "unauthorized", nil))
		return
	}
	limit := parseIntQuery(r, "limit", 20)
	offset := parseIntQuery(r, "offset", 0)
	items, total, err := h.Svc.List(r.Context(), reqUser, limit, offset)
	if err != nil {
		middleware.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(ListResponse[domain.Budget]{Items: items, Total: total, Limit: limit, Offset: offset})
}
