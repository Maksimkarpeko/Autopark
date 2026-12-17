package handler

import (
	"net/http"

	"autoschool/internal/dto"
	"autoschool/internal/service"
	"autoschool/pkg/response"
)

type MaterialHandler struct {
	svc service.IMaterialService
}

func NewMaterialHandler(svc service.IMaterialService) *MaterialHandler {
	return &MaterialHandler{svc: svc}
}

// GET /api/v1/materials?search=&page=&pageSize=
func (h *MaterialHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := h.svc.ListMaterials(r.Context(), actorFrom(r), dto.MaterialListQuery{
		Search: q.Get("search"), Page: queryInt(r, "page"), PageSize: queryInt(r, "pageSize"),
	})
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// GET /api/v1/materials/{id}
func (h *MaterialHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	res, err := h.svc.GetMaterial(r.Context(), actorFrom(r), id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// POST /api/v1/materials
func (h *MaterialHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.MaterialRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.CreateMaterial(r.Context(), actorFrom(r), req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, res)
}

// PUT /api/v1/materials/{id}
func (h *MaterialHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req dto.MaterialRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.UpdateMaterial(r.Context(), actorFrom(r), id, req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// POST /api/v1/material-usage
func (h *MaterialHandler) CreateUsage(w http.ResponseWriter, r *http.Request) {
	var req dto.MaterialUsageRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.CreateUsage(r.Context(), actorFrom(r), req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, res)
}

// GET /api/v1/material-usage?from=&to=&materialId=&vehicleId=&page=&pageSize=
func (h *MaterialHandler) Usage(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := h.svc.ListUsage(r.Context(), actorFrom(r), dto.MaterialUsageQuery{
		From: q.Get("from"), To: q.Get("to"),
		MaterialID: int64(queryInt(r, "materialId")), VehicleID: int64(queryInt(r, "vehicleId")),
		Page: queryInt(r, "page"), PageSize: queryInt(r, "pageSize"),
	})
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// GET /api/v1/materials/report?from=&to=
func (h *MaterialHandler) Report(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := h.svc.Report(r.Context(), actorFrom(r), q.Get("from"), q.Get("to"))
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// GET /api/v1/vehicles/utilization?from=&to=
func (h *MaterialHandler) VehicleUtilization(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := h.svc.VehicleUtilization(r.Context(), actorFrom(r), q.Get("from"), q.Get("to"))
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// ---------- Псевдонимы на случай другого именования при регистрации роутов ----------

func (h *MaterialHandler) ListMaterials(w http.ResponseWriter, r *http.Request) { h.List(w, r) }
func (h *MaterialHandler) GetMaterial(w http.ResponseWriter, r *http.Request)   { h.Get(w, r) }
func (h *MaterialHandler) CreateMaterial(w http.ResponseWriter, r *http.Request) {
	h.Create(w, r)
}
func (h *MaterialHandler) UpdateMaterial(w http.ResponseWriter, r *http.Request) { h.Update(w, r) }
func (h *MaterialHandler) AddUsage(w http.ResponseWriter, r *http.Request)       { h.CreateUsage(w, r) }
func (h *MaterialHandler) ListUsage(w http.ResponseWriter, r *http.Request)      { h.Usage(w, r) }
func (h *MaterialHandler) MaterialReport(w http.ResponseWriter, r *http.Request) { h.Report(w, r) }
func (h *MaterialHandler) Utilization(w http.ResponseWriter, r *http.Request) {
	h.VehicleUtilization(w, r)
}
