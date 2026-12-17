package service

import (
	"context"

	"autoschool/internal/dto"
	"autoschool/internal/model"
	"autoschool/internal/repository"
)

// IAuditService — чтение журнала действий (только администратор, проверка в роутере).
type IAuditService interface {
	List(ctx context.Context, filter dto.AuditListQuery) (*dto.AuditPage, error)
	Get(ctx context.Context, id int64) (*dto.AuditResponse, error)
}

type auditService struct {
	audit repository.IAuditRepo
}

func NewAuditService(audit repository.IAuditRepo) IAuditService {
	return &auditService{audit: audit}
}

func (s *auditService) List(ctx context.Context, filter dto.AuditListQuery) (*dto.AuditPage, error) {
	page, size := normalizePage(filter.Page, filter.PageSize)
	filter.Page, filter.PageSize = page, size

	rows, err := s.audit.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	total, err := s.audit.Count(ctx, filter)
	if err != nil {
		return nil, err
	}

	items := make([]dto.AuditResponse, 0, len(rows))
	for _, e := range rows {
		items = append(items, toAuditResponse(e))
	}
	return &dto.AuditPage{Items: items, Total: total, Page: page, PageSize: size}, nil
}

func (s *auditService) Get(ctx context.Context, id int64) (*dto.AuditResponse, error) {
	e, err := s.audit.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := toAuditResponse(*e)
	return &resp, nil
}

func toAuditResponse(e model.AuditEntry) dto.AuditResponse {
	return dto.AuditResponse{
		ID: e.ID, UserID: e.UserID, Role: e.Role, Action: e.Action,
		Entity: e.Entity, EntityID: e.EntityID, Path: e.Path,
		Status: e.Status, IP: e.IP, Details: e.Details, CreatedAt: e.CreatedAt,
	}
}
