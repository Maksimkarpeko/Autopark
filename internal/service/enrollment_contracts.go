package service

import (
	"context"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"autoschool/internal/apperror"
	"autoschool/internal/dto"
	"autoschool/internal/model"
)

var contractStatuses = []string{"active", "completed", "terminated"}

func (s *enrollmentService) ListStudentContracts(ctx context.Context, studentID int64) ([]dto.ContractResponse, error) {
	if _, err := s.students.GetStudent(ctx, studentID); err != nil {
		return nil, err
	}
	list, err := s.students.ListContracts(ctx, studentID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.ContractResponse, 0, len(list))
	for _, c := range list {
		out = append(out, toContract(c))
	}
	return out, nil
}

func (s *enrollmentService) GetContract(ctx context.Context, id int64) (*dto.ContractResponse, error) {
	c, err := s.students.GetContract(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := toContract(*c)
	return &resp, nil
}

func (s *enrollmentService) AddContract(ctx context.Context, studentID int64, req dto.ContractRequest) (*dto.ContractResponse, error) {
	if _, err := s.students.GetStudent(ctx, studentID); err != nil {
		return nil, err
	}
	c, err := contractFromRequest(req)
	if err != nil {
		return nil, err
	}
	c.StudentID = studentID
	id, err := s.students.CreateContract(ctx, c)
	if err != nil {
		return nil, err
	}
	return s.GetContract(ctx, id)
}

func (s *enrollmentService) UpdateContract(ctx context.Context, id int64, req dto.ContractRequest) (*dto.ContractResponse, error) {
	c, err := contractFromRequest(req)
	if err != nil {
		return nil, err
	}
	c.ID = id
	if err := s.students.UpdateContract(ctx, c); err != nil {
		return nil, err
	}
	return s.GetContract(ctx, id)
}

// TerminateContract — «удаление» договора: расторжение, запись остаётся для истории.
func (s *enrollmentService) TerminateContract(ctx context.Context, id int64) error {
	c, err := s.students.GetContract(ctx, id)
	if err != nil {
		return err
	}
	c.Status = "terminated"
	return s.students.UpdateContract(ctx, *c)
}

func contractFromRequest(req dto.ContractRequest) (model.Contract, error) {
	number := strings.TrimSpace(req.Number)
	if req.Status == "" {
		req.Status = "active"
	}

	switch {
	case number == "" || utf8.RuneCountInString(number) > 50:
		return model.Contract{}, apperror.Validation("Номер договора: от 1 до 50 символов")
	case !slices.Contains(contractStatuses, req.Status):
		return model.Contract{}, apperror.Validation("Статус договора: active, completed или terminated")
	case req.Price < 0 || req.Price > 1_000_000:
		return model.Contract{}, apperror.Validation("Стоимость: от 0 до 1 000 000")
	}
	signed, err := time.Parse(dateLayout, strings.TrimSpace(req.SignedAt))
	if err != nil {
		return model.Contract{}, apperror.Validation("Дата заключения в формате ГГГГ-ММ-ДД")
	}

	return model.Contract{
		Number: number, SignedAt: signed.Format(dateLayout), Price: req.Price, Status: req.Status,
		Note:               emptyToNil(strings.TrimSpace(req.Note)),
		ArchiveNumber:      emptyToNil(strings.TrimSpace(req.ArchiveNumber)),
		PDNConsentReceived: req.PDNConsentReceived,
	}, nil
}

func toContract(c model.Contract) dto.ContractResponse {
	return dto.ContractResponse{
		ID: c.ID, StudentID: c.StudentID, Number: c.Number, SignedAt: c.SignedAt, Price: c.Price,
		Status: c.Status, Note: c.Note, ArchiveNumber: c.ArchiveNumber, PDNConsentReceived: c.PDNConsentReceived,
	}
}
