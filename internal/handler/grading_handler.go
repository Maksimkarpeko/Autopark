package handler

import (
	"net/http"

	"autoschool/internal/dto"
	"autoschool/internal/service"
	"autoschool/pkg/response"
)

// GradingHandler — отметки посещаемости, результаты, экзамены и пересдачи.
// Доступ: admin (всё), teacher (теория), instructor (практика).
type GradingHandler struct {
	svc service.IGradingStaffService
}

func NewGradingHandler(svc service.IGradingStaffService) *GradingHandler {
	return &GradingHandler{svc: svc}
}

func (h *GradingHandler) kind(r *http.Request) string {
	return r.PathValue("kind")
}

func (h *GradingHandler) Attendance(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	res, err := h.svc.Attendance(r.Context(), actorFrom(r), h.kind(r), id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

func (h *GradingHandler) SaveAttendance(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req dto.AttendanceRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.SaveAttendance(r.Context(), actorFrom(r), h.kind(r), id, req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

func (h *GradingHandler) Results(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := h.svc.Results(r.Context(), actorFrom(r), dto.ResultListQuery{
		StudentID: int64(queryInt(r, "studentId")), Kind: q.Get("kind"),
		From: q.Get("from"), To: q.Get("to"),
		Page: queryInt(r, "page"), PageSize: queryInt(r, "pageSize"),
	})
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

func (h *GradingHandler) CreateResult(w http.ResponseWriter, r *http.Request) {
	var req dto.ResultRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.CreateResult(r.Context(), actorFrom(r), req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, res)
}

func (h *GradingHandler) UpdateResult(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req dto.ResultRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.UpdateResult(r.Context(), actorFrom(r), id, req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

func (h *GradingHandler) DeleteResult(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.svc.DeleteResult(r.Context(), actorFrom(r), id); err != nil {
		response.FromError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *GradingHandler) Exams(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := h.svc.Exams(r.Context(), actorFrom(r), dto.ExamListQuery{
		GroupID: int64(queryInt(r, "groupId")), Kind: q.Get("kind"), Status: q.Get("status"),
		From: q.Get("from"), To: q.Get("to"),
		Page: queryInt(r, "page"), PageSize: queryInt(r, "pageSize"),
	})
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

func (h *GradingHandler) CreateExam(w http.ResponseWriter, r *http.Request) {
	var req dto.ExamRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.CreateExam(r.Context(), actorFrom(r), req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, res)
}

func (h *GradingHandler) Exam(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	res, err := h.svc.Exam(r.Context(), actorFrom(r), id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

func (h *GradingHandler) UpdateExam(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req dto.ExamRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.UpdateExam(r.Context(), actorFrom(r), id, req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

func (h *GradingHandler) CancelExam(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	res, err := h.svc.CancelExam(r.Context(), actorFrom(r), id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

func (h *GradingHandler) ExamResults(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	res, err := h.svc.ExamResults(r.Context(), actorFrom(r), id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

func (h *GradingHandler) RecordExamResult(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req dto.ExamResultRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.RecordExamResult(r.Context(), actorFrom(r), id, req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, res)
}

func (h *GradingHandler) DeleteExamResult(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.svc.DeleteExamResult(r.Context(), actorFrom(r), id); err != nil {
		response.FromError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
