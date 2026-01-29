package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/gargulitaaa/finance-analyzer/internal/domain"
	ierrs "github.com/gargulitaaa/finance-analyzer/internal/errors"
	"github.com/gargulitaaa/finance-analyzer/internal/repository"
	"github.com/gargulitaaa/finance-analyzer/internal/service"
	"github.com/gargulitaaa/finance-analyzer/internal/transport/http/middleware"
)

type TransactionHandler struct {
	Svc *service.TransactionService
}

type createTransactionReq struct {
	UserID      int64                `json:"user_id,omitempty"`
	Type        domain.TransactionType `json:"type"`
	Category    string               `json:"category"`
	AmountCents int64                `json:"amount_cents"`
	Currency    string               `json:"currency"`
	OccurredAt  time.Time            `json:"occurred_at"`
	Note        string               `json:"note"`
}

func (h *TransactionHandler) Create(w http.ResponseWriter, r *http.Request) {
	reqUser, ok := middleware.UserFromContext(r.Context())
	if !ok {
		middleware.WriteError(w, ierrs.New(ierrs.KindUnauth, "UNAUTH", "unauthorized", nil))
		return
	}
	var req createTransactionReq
	if !decodeJSON(w, r, &req) {
		return
	}
	t := &domain.Transaction{
		UserID:      req.UserID,
		Type:        req.Type,
		Category:    req.Category,
		AmountCents: req.AmountCents,
		Currency:    req.Currency,
		OccurredAt:  req.OccurredAt,
		Note:        req.Note,
	}
	created, err := h.Svc.Create(r.Context(), reqUser, t)
	if err != nil {
		middleware.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(created)
}

func (h *TransactionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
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

func (h *TransactionHandler) List(w http.ResponseWriter, r *http.Request) {
	reqUser, ok := middleware.UserFromContext(r.Context())
	if !ok {
		middleware.WriteError(w, ierrs.New(ierrs.KindUnauth, "UNAUTH", "unauthorized", nil))
		return
	}
	limit := parseIntQuery(r, "limit", 20)
	offset := parseIntQuery(r, "offset", 0)

	var f repository.TransactionFilter
	if v := r.URL.Query().Get("user_id"); v != "" {
		if id, err := strconv.ParseInt(v, 10, 64); err == nil {
			f.UserID = &id
		}
	}
	if v := r.URL.Query().Get("from"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			f.From = &t
		}
	}
	if v := r.URL.Query().Get("to"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			f.To = &t
		}
	}
	if v := r.URL.Query().Get("category"); v != "" {
		f.Category = &v
	}
	if v := r.URL.Query().Get("type"); v != "" {
		tt := domain.TransactionType(v)
		f.Type = &tt
	}

	items, total, err := h.Svc.List(r.Context(), reqUser, f, limit, offset)
	if err != nil {
		middleware.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(ListResponse[domain.Transaction]{Items: items, Total: total, Limit: limit, Offset: offset})
}
