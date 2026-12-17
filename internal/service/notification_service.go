package service

import (
	"context"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"autoschool/internal/apperror"
	"autoschool/internal/dto"
	"autoschool/internal/model"
	"autoschool/internal/repository"
)

// INotificationService — уведомления: свои уведомления и рассылки по роли.
type INotificationService interface {
	List(ctx context.Context, actor Actor, q dto.NotificationListQuery) (*dto.NotificationPage, error)
	UnreadCount(ctx context.Context, actor Actor) (*dto.UnreadCountResponse, error)
	MarkRead(ctx context.Context, actor Actor, id int64) (*dto.NotificationResponse, error)
	MarkAllRead(ctx context.Context, actor Actor) error
	Create(ctx context.Context, actor Actor, req dto.CreateNotificationRequest) (*dto.NotificationResponse, error)
}

type notificationService struct {
	notifications repository.INotificationRepo
	users         repository.IUserRepo
}

func NewNotificationService(notifications repository.INotificationRepo, users repository.IUserRepo) INotificationService {
	return &notificationService{notifications: notifications, users: users}
}

// Роли, по которым можно сделать рассылку (все шесть).
var notificationRoles = []string{
	model.RoleStudent, model.RoleTeacher, model.RoleInstructor,
	model.RoleAdmin, model.RoleHR, model.RoleMechanic,
}

func (s *notificationService) List(ctx context.Context, actor Actor, q dto.NotificationListQuery) (*dto.NotificationPage, error) {
	page, size := normalizePage(q.Page, q.PageSize)
	rows, err := s.notifications.ListForUser(ctx, actor.UserID, actor.Role, q.UnreadOnly, page, size)
	if err != nil {
		return nil, err
	}
	total, err := s.notifications.CountForUserFiltered(ctx, actor.UserID, actor.Role, q.UnreadOnly)
	if err != nil {
		return nil, err
	}

	items := make([]dto.NotificationResponse, 0, len(rows))
	for _, n := range rows {
		items = append(items, toNotificationResponse(n))
	}
	return &dto.NotificationPage{Items: items, Total: total, Page: page, PageSize: size}, nil
}

func (s *notificationService) UnreadCount(ctx context.Context, actor Actor) (*dto.UnreadCountResponse, error) {
	n, err := s.notifications.CountForUser(ctx, actor.UserID, actor.Role)
	if err != nil {
		return nil, err
	}
	return &dto.UnreadCountResponse{Count: n}, nil
}

// visibleTo: персональное уведомление видит только его владелец;
// рассылку — пользователь с подходящей ролью (role NULL — рассылка всем).
func visibleTo(n *model.Notification, actor Actor) bool {
	if n.UserID != nil {
		return *n.UserID == actor.UserID
	}
	return n.Role == nil || *n.Role == actor.Role
}

func (s *notificationService) MarkRead(ctx context.Context, actor Actor, id int64) (*dto.NotificationResponse, error) {
	n, err := s.notifications.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if !visibleTo(n, actor) {
		return nil, apperror.ErrForbidden
	}
	if err := s.notifications.MarkRead(ctx, id, actor.UserID); err != nil {
		return nil, err
	}
	updated, err := s.notifications.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := toNotificationResponse(*updated)
	return &resp, nil
}

func (s *notificationService) MarkAllRead(ctx context.Context, actor Actor) error {
	return s.notifications.MarkAllRead(ctx, actor.UserID, actor.Role)
}

func (s *notificationService) Create(ctx context.Context, actor Actor, req dto.CreateNotificationRequest) (*dto.NotificationResponse, error) {
	if actor.Role != model.RoleAdmin && actor.Role != model.RoleHR {
		return nil, apperror.ErrForbidden
	}

	title, body := strings.TrimSpace(req.Title), strings.TrimSpace(req.Body)
	role := strings.TrimSpace(req.Role)
	kind := strings.TrimSpace(req.Kind)
	if kind == "" {
		kind = "info"
	}

	switch {
	case req.UserID == nil && role == "":
		return nil, apperror.Validation("Укажите userId или role")
	case req.UserID != nil && *req.UserID <= 0:
		return nil, apperror.Validation("Некорректный userId")
	case role != "" && !slices.Contains(notificationRoles, role):
		return nil, apperror.Validation("Неизвестная роль")
	case title == "" || utf8.RuneCountInString(title) > 200:
		return nil, apperror.Validation("Заголовок: от 1 до 200 символов")
	case body == "" || utf8.RuneCountInString(body) > 2000:
		return nil, apperror.Validation("Текст уведомления: от 1 до 2000 символов")
	case utf8.RuneCountInString(kind) > 32:
		return nil, apperror.Validation("Тип уведомления слишком длинный (максимум 32 символа)")
	}

	if req.UserID != nil {
		if _, err := s.users.FindByID(ctx, *req.UserID); err != nil {
			if errors.Is(err, apperror.ErrNotFound) {
				return nil, apperror.Validation("Пользователь не найден")
			}
			return nil, err
		}
	}

	n := model.Notification{
		UserID: req.UserID,
		Title:  title,
		Body:   body,
		Kind:   kind,
	}
	if role != "" {
		n.Role = &role
	}

	id, err := s.notifications.Create(ctx, n)
	if err != nil {
		return nil, err
	}
	created, err := s.notifications.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := toNotificationResponse(*created)
	return &resp, nil
}

func toNotificationResponse(n model.Notification) dto.NotificationResponse {
	return dto.NotificationResponse{
		ID: n.ID, UserID: n.UserID, Role: n.Role, Title: n.Title, Body: n.Body,
		Kind: n.Kind, IsRead: n.IsRead, CreatedAt: n.CreatedAt, ReadAt: n.ReadAt,
	}
}
