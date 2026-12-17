package handler

import (
	"net/http"
	"strings"

	"autoschool/internal/dto"
	"autoschool/internal/service"
	"autoschool/pkg/response"
)

// NotificationHandler — уведомления текущего пользователя и рассылки.
type NotificationHandler struct {
	svc service.INotificationService
}

func NewNotificationHandler(svc service.INotificationService) *NotificationHandler {
	return &NotificationHandler{svc: svc}
}

// GET /api/v1/notifications?unreadOnly=1&page=1&pageSize=20
func (h *NotificationHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	unread := q.Get("unreadOnly")
	res, err := h.svc.List(r.Context(), actorFrom(r), dto.NotificationListQuery{
		UnreadOnly: unread == "1" || strings.EqualFold(unread, "true"),
		Page:       queryInt(r, "page"),
		PageSize:   queryInt(r, "pageSize"),
	})
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// GET /api/v1/notifications/unread-count
func (h *NotificationHandler) UnreadCount(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.UnreadCount(r.Context(), actorFrom(r))
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// POST /api/v1/notifications/{id}/read
func (h *NotificationHandler) MarkRead(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	res, err := h.svc.MarkRead(r.Context(), actorFrom(r), id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// POST /api/v1/notifications/read-all
func (h *NotificationHandler) MarkAllRead(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.MarkAllRead(r.Context(), actorFrom(r)); err != nil {
		response.FromError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// POST /api/v1/notifications — только admin/hr (проверка роли в роутере и в сервисе).
func (h *NotificationHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateNotificationRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.Create(r.Context(), actorFrom(r), req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, res)
}
