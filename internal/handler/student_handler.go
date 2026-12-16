package handler

import (
	"autoschool/internal/dto"
	"net/http"

	"autoschool/internal/middleware"
	"autoschool/internal/service"
	"autoschool/pkg/response"
)

type StudentHandler struct {
	svc service.IEnrollmentService
}

func NewStudentHandler(svc service.IEnrollmentService) *StudentHandler {
	return &StudentHandler{svc: svc}
}

// GET /api/v1/students/me/profile  (роль: student)
func (h *StudentHandler) Profile(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.GetMyProfile(r.Context(), middleware.UserID(r.Context()))
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// PUT /api/v1/students/me  (роль: student)
func (h *StudentHandler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	var req dto.UpdateContactsRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.UpdateMyContacts(r.Context(), middleware.UserID(r.Context()), req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// GET /api/v1/students/me/documents  (роль: student)
func (h *StudentHandler) Documents(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.ListMyDocuments(r.Context(), middleware.UserID(r.Context()))
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// GET /api/v1/students?search=&groupId=&status=&page=&pageSize=
func (h *StudentHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := h.svc.ListStudents(r.Context(), dto.StudentListQuery{
		Search: q.Get("search"), Status: q.Get("status"), GroupID: int64(queryInt(r, "groupId")),
		Page: queryInt(r, "page"), PageSize: queryInt(r, "pageSize"),
	})
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// POST /api/v1/students
func (h *StudentHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateStudentRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.CreateStudent(r.Context(), req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, res)
}

// GET /api/v1/students/{id}
func (h *StudentHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	res, err := h.svc.GetStudent(r.Context(), id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// PUT /api/v1/students/{id}
func (h *StudentHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req dto.StudentRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.UpdateStudent(r.Context(), id, req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// PUT /api/v1/students/{id}/enrollment
func (h *StudentHandler) Enroll(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req dto.EnrollmentRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.ChangeEnrollment(r.Context(), id, req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// POST /api/v1/students/{id}/account
func (h *StudentHandler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req dto.AccountRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.CreateStudentAccount(r.Context(), id, req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, res)
}

// DELETE /api/v1/students/{id} — отчисление
func (h *StudentHandler) Expel(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.svc.ExpelStudent(r.Context(), id); err != nil {
		response.FromError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GET /api/v1/students/{id}/documents
func (h *StudentHandler) DocumentsOf(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	res, err := h.svc.ListStudentDocuments(r.Context(), id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// POST /api/v1/students/{id}/documents
func (h *StudentHandler) AddDocument(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req dto.DocumentRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.AddDocument(r.Context(), id, req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, res)
}

// PUT /api/v1/documents/{id}
func (h *StudentHandler) EditDocument(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req dto.DocumentRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.UpdateDocument(r.Context(), id, req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// DELETE /api/v1/documents/{id}
func (h *StudentHandler) RemoveDocument(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.svc.DeleteDocument(r.Context(), id); err != nil {
		response.FromError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GET /api/v1/students/{id}/contracts
func (h *StudentHandler) ContractsOf(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	res, err := h.svc.ListStudentContracts(r.Context(), id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// POST /api/v1/students/{id}/contracts
func (h *StudentHandler) AddContract(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req dto.ContractRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.AddContract(r.Context(), id, req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, res)
}

// GET /api/v1/contracts/{id}
func (h *StudentHandler) GetContract(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	res, err := h.svc.GetContract(r.Context(), id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// PUT /api/v1/contracts/{id}
func (h *StudentHandler) EditContract(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req dto.ContractRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.UpdateContract(r.Context(), id, req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// DELETE /api/v1/contracts/{id} — расторжение
func (h *StudentHandler) TerminateContract(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.svc.TerminateContract(r.Context(), id); err != nil {
		response.FromError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
