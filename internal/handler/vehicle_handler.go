package handler

import (
	"net/http"

	"autoschool/internal/dto"
	"autoschool/internal/service"
	"autoschool/pkg/response"
)

type VehicleHandler struct {
	svc service.IFleetService
}

func NewVehicleHandler(svc service.IFleetService) *VehicleHandler {
	return &VehicleHandler{svc: svc}
}

// GET /api/v1/vehicles?search=&status=&transmission=&instructorId=&page=&pageSize=
func (h *VehicleHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := h.svc.ListVehicles(r.Context(), dto.VehicleListQuery{
		Search: q.Get("search"), Status: q.Get("status"), Transmission: q.Get("transmission"),
		InstructorID: int64(queryInt(r, "instructorId")),
		Page:         queryInt(r, "page"), PageSize: queryInt(r, "pageSize"),
	})
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// GET /api/v1/vehicles/{id}
func (h *VehicleHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	res, err := h.svc.GetVehicle(r.Context(), id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// POST /api/v1/vehicles
func (h *VehicleHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.VehicleRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.CreateVehicle(r.Context(), req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, res)
}

// PUT /api/v1/vehicles/{id}
func (h *VehicleHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req dto.VehicleRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.UpdateVehicle(r.Context(), id, req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// PUT /api/v1/vehicles/{id}/status
func (h *VehicleHandler) SetStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req dto.VehicleStatusRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.ChangeStatus(r.Context(), id, req.Status)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// DELETE /api/v1/vehicles/{id} — списание
func (h *VehicleHandler) Retire(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.svc.Retire(r.Context(), id); err != nil {
		response.FromError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GET /api/v1/vehicles/{id}/maintenance
func (h *VehicleHandler) Maintenance(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	res, err := h.svc.ListMaintenance(r.Context(), id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// POST /api/v1/vehicles/{id}/maintenance
func (h *VehicleHandler) AddMaintenance(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req dto.MaintenanceRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.AddMaintenance(r.Context(), actorFrom(r), id, req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, res)
}

// DELETE /api/v1/maintenance/{id}
func (h *VehicleHandler) DeleteMaintenance(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.svc.DeleteMaintenance(r.Context(), id); err != nil {
		response.FromError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---------- Учебные площадки ----------

// GET /api/v1/sites?search=&page=&pageSize=
func (h *VehicleHandler) Sites(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.ListSites(r.Context(), r.URL.Query().Get("search"),
		queryInt(r, "page"), queryInt(r, "pageSize"))
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// GET /api/v1/sites/{id}
func (h *VehicleHandler) GetSite(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	res, err := h.svc.GetSite(r.Context(), id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// POST /api/v1/sites
func (h *VehicleHandler) CreateSite(w http.ResponseWriter, r *http.Request) {
	var req dto.SiteRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.CreateSite(r.Context(), req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, res)
}

// PUT /api/v1/sites/{id}
func (h *VehicleHandler) UpdateSite(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req dto.SiteRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.UpdateSite(r.Context(), id, req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// DELETE /api/v1/sites/{id}
func (h *VehicleHandler) DeleteSite(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.svc.DeleteSite(r.Context(), id); err != nil {
		response.FromError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
