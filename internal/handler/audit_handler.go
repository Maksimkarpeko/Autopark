package handler

import (
	"net/http"

	"autoschool/internal/dto"
	"autoschool/internal/service"
	"autoschool/pkg/response"
)

// AuditHandler — журнал действий (только администратор, проверка роли в роутере).
type AuditHandler struct {
	svc service.IAuditService
}

func NewAuditHandler(svc service.IAuditService) *AuditHandler {
	return &AuditHandler{svc: svc}
}

// GET /api/v1/audit-log?actorId=&action=&entity=&from=&to=&page=&pageSize=
func (h *AuditHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := h.svc.List(r.Context(), dto.AuditListQuery{
		ActorID:  int64(queryInt(r, "actorId")),
		Action:   q.Get("action"),
		Entity:   q.Get("entity"),
		From:     q.Get("from"),
		To:       q.Get("to"),
		Page:     queryInt(r, "page"),
		PageSize: queryInt(r, "pageSize"),
	})
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// GET /api/v1/audit-log/{id}
func (h *AuditHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	res, err := h.svc.Get(r.Context(), id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}
