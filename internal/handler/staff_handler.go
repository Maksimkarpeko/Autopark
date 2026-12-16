package handler

import (
	"net/http"

	"autoschool/internal/dto"
	"autoschool/internal/middleware"
	"autoschool/internal/service"
	"autoschool/pkg/response"
)

// StaffHandler — «StaffController (Сотрудники)». Доступ: admin, hr.
type StaffHandler struct {
	svc service.IStaffService
}

func NewStaffHandler(svc service.IStaffService) *StaffHandler {
	return &StaffHandler{svc: svc}
}

// GET /api/v1/employees?search=&position=&status=&page=1&pageSize=20
func (h *StaffHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := h.svc.List(r.Context(), dto.StaffListQuery{
		Search: q.Get("search"), Position: q.Get("position"), Status: q.Get("status"),
		Page: queryInt(r, "page"), PageSize: queryInt(r, "pageSize"),
	})
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// GET /api/v1/employees/structure
func (h *StaffHandler) Structure(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.Structure(r.Context())
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// POST /api/v1/employees
func (h *StaffHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateEmployeeRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.Create(r.Context(), req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, res)
}

// GET /api/v1/employees/{id}
func (h *StaffHandler) Get(w http.ResponseWriter, r *http.Request) {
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

// PUT /api/v1/employees/{id}
func (h *StaffHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req dto.EmployeeRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.Update(r.Context(), id, req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// PUT /api/v1/employees/{id}/assignment
func (h *StaffHandler) ChangeAssignment(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req dto.AssignmentRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.ChangeAssignment(r.Context(), middleware.UserID(r.Context()), id, req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// POST /api/v1/employees/{id}/account
func (h *StaffHandler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req dto.AccountRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.CreateAccount(r.Context(), id, req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, res)
}

// DELETE /api/v1/employees/{id} — увольнение
func (h *StaffHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.svc.Dismiss(r.Context(), middleware.UserID(r.Context()), id); err != nil {
		response.FromError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
