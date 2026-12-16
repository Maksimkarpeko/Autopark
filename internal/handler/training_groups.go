package handler

import (
	"net/http"

	"autoschool/internal/dto"
	"autoschool/pkg/response"
)

// GET /api/v1/groups?search=&status=&teacherId=&page=&pageSize=
func (h *TrainingHandler) Groups(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := h.enrollment.ListGroups(r.Context(), actorFrom(r), dto.GroupListQuery{
		Search: q.Get("search"), Status: q.Get("status"), TeacherID: int64(queryInt(r, "teacherId")),
		Page: queryInt(r, "page"), PageSize: queryInt(r, "pageSize"),
	})
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// GET /api/v1/groups/{id}
func (h *TrainingHandler) GetGroup(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	res, err := h.enrollment.GetGroup(r.Context(), actorFrom(r), id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// GET /api/v1/groups/{id}/students
func (h *TrainingHandler) GroupStudents(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	res, err := h.enrollment.GroupStudents(r.Context(), actorFrom(r), id,
		queryInt(r, "page"), queryInt(r, "pageSize"))
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// POST /api/v1/groups
func (h *TrainingHandler) CreateGroup(w http.ResponseWriter, r *http.Request) {
	var req dto.GroupRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.enrollment.CreateGroup(r.Context(), req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, res)
}

// PUT /api/v1/groups/{id}
func (h *TrainingHandler) UpdateGroup(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req dto.GroupRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.enrollment.UpdateGroup(r.Context(), id, req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// DELETE /api/v1/groups/{id}
func (h *TrainingHandler) DeleteGroup(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.enrollment.DeleteGroup(r.Context(), id); err != nil {
		response.FromError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
