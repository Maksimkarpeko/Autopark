package handler

import (
	"net/http"

	"autoschool/internal/dto"
	"autoschool/pkg/response"
)

// GET /api/v1/lessons?kind=&from=&to=&groupId=&personId=&studentId=&status=
// Без from/to показывается текущая неделя.
func (h *TrainingHandler) StaffLessons(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := h.schedule.ListLessons(r.Context(), actorFrom(r), dto.LessonListQuery{
		Kind: q.Get("kind"), From: q.Get("from"), To: q.Get("to"), Status: q.Get("status"),
		GroupID: int64(queryInt(r, "groupId")), PersonID: int64(queryInt(r, "personId")),
		StudentID: int64(queryInt(r, "studentId")),
	})
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// GET /api/v1/lessons/workload?from=&to=
func (h *TrainingHandler) Workload(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := h.schedule.Workload(r.Context(), actorFrom(r), q.Get("from"), q.Get("to"))
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// GET /api/v1/lessons/{kind}/{id}
func (h *TrainingHandler) StaffLesson(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	res, err := h.schedule.StaffLesson(r.Context(), actorFrom(r), r.PathValue("kind"), id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// POST /api/v1/lessons/{kind}
func (h *TrainingHandler) CreateLesson(w http.ResponseWriter, r *http.Request) {
	var req dto.LessonRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.schedule.CreateLesson(r.Context(), actorFrom(r), r.PathValue("kind"), req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, res)
}

// PUT /api/v1/lessons/{kind}/{id}
func (h *TrainingHandler) UpdateLesson(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req dto.LessonRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.schedule.UpdateLesson(r.Context(), actorFrom(r), r.PathValue("kind"), id, req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// PUT /api/v1/lessons/{kind}/{id}/reschedule
func (h *TrainingHandler) RescheduleLesson(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req dto.RescheduleRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.schedule.RescheduleLesson(r.Context(), actorFrom(r), r.PathValue("kind"), id, req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// POST /api/v1/lessons/{kind}/{id}/cancel
func (h *TrainingHandler) CancelLesson(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	res, err := h.schedule.CancelLesson(r.Context(), actorFrom(r), r.PathValue("kind"), id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}
