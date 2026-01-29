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

type ReportHandler struct {
	Svc *service.ReportService
}

func (h *ReportHandler) GetByID(w http.ResponseWriter, r *http.Request) {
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

func (h *ReportHandler) List(w http.ResponseWriter, r *http.Request) {
	reqUser, ok := middleware.UserFromContext(r.Context())
	if !ok {
		middleware.WriteError(w, ierrs.New(ierrs.KindUnauth, "UNAUTH", "unauthorized", nil))
		return
	}
	limit := parseIntQuery(r, "limit", 20)
	offset := parseIntQuery(r, "offset", 0)
	targetUserID := int64(0)
	if v := r.URL.Query().Get("user_id"); v != "" {
		if id, err := strconv.ParseInt(v, 10, 64); err == nil {
			targetUserID = id
		}
	}
	var month *time.Time
	if v := r.URL.Query().Get("month"); v != "" {
		if t, err := time.Parse("2006-01", v); err == nil {
			month = &t
		}
	}
	items, total, err := h.Svc.List(r.Context(), reqUser, targetUserID, month, limit, offset)
	if err != nil {
		middleware.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(ListResponse[domain.Report]{Items: items, Total: total, Limit: limit, Offset: offset})
}
