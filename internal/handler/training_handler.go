package handler

import (
	"net/http"
	"strconv"

	"autoschool/internal/apperror"
	"autoschool/internal/middleware"
	"autoschool/internal/service"
	"autoschool/pkg/response"
)

// TrainingHandler — «TrainingController (группы, занятия, экзамены)» с диаграммы.
type TrainingHandler struct {
	schedule   service.IScheduleService
	grading    service.IGradingService
	enrollment service.IEnrollmentService
}

func NewTrainingHandler(schedule service.IScheduleService, grading service.IGradingService,
	enrollment service.IEnrollmentService) *TrainingHandler {
	return &TrainingHandler{schedule: schedule, grading: grading, enrollment: enrollment}
}

// GET /api/v1/students/me/schedule/summary
func (h *TrainingHandler) ScheduleSummary(w http.ResponseWriter, r *http.Request) {
	res, err := h.schedule.Summary(r.Context(), middleware.UserID(r.Context()))
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// GET /api/v1/students/me/schedule?tab=upcoming|past|all&type=all|theory|practice
func (h *TrainingHandler) Schedule(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := h.schedule.List(r.Context(), middleware.UserID(r.Context()), q.Get("tab"), q.Get("type"))
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// GET /api/v1/students/me/lessons/{kind}/{id}
func (h *TrainingHandler) Lesson(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		response.FromError(w, apperror.Validation("Некорректный id занятия"))
		return
	}
	res, err := h.schedule.Lesson(r.Context(), middleware.UserID(r.Context()), r.PathValue("kind"), id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// GET /api/v1/students/me/exams/next
func (h *TrainingHandler) NextExam(w http.ResponseWriter, r *http.Request) {
	res, err := h.grading.NextExam(r.Context(), middleware.UserID(r.Context()))
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// GET /api/v1/students/me/exams
func (h *TrainingHandler) Exams(w http.ResponseWriter, r *http.Request) {
	res, err := h.grading.Exams(r.Context(), middleware.UserID(r.Context()))
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// GET /api/v1/students/me/results?type=all|theory|practice|exam
func (h *TrainingHandler) Results(w http.ResponseWriter, r *http.Request) {
	res, err := h.grading.Results(r.Context(), middleware.UserID(r.Context()), r.URL.Query().Get("type"))
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}
