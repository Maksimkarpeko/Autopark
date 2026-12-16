package service

import (
	"autoschool/internal/apperror"
	"autoschool/internal/dto"
	"autoschool/internal/model"
	"autoschool/internal/repository"
	"autoschool/pkg/hash"
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"
)

func validateEmail(email string) error {
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email {
		return apperror.Validation("Некорректный email")
	}
	return nil
}

func validatePassword(pw string) error {
	if utf8.RuneCountInString(pw) < 8 {
		return apperror.Validation("Пароль должен содержать не менее 8 символов")
	}
	if len(pw) > 72 { // ограничение bcrypt
		return apperror.Validation("Пароль слишком длинный (максимум 72 байта)")
	}
	return nil
}

// normalizePage: страница ≥ 1, размер от 1 до 100 (по умолчанию 20).
func normalizePage(page, size int) (int, int) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	return page, min(size, 100)
}

// paginate режет уже отфильтрованный список на страницу.
func paginate[T any](items []T, page, size int) (chunk []T, total, p, sz int) {
	p, sz = normalizePage(page, size)
	total = len(items)
	start := min((p-1)*sz, total)
	end := min(start+sz, total)
	return items[start:end], total, p, sz
}

func todayUTC() time.Time {
	n := time.Now()
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
}

// buildNewAccount проверяет логин и пароль и готовит учётную запись с хешем пароля.
func buildNewAccount(req dto.AccountRequest, role string) (*repository.NewAccount, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if err := validateEmail(email); err != nil {
		return nil, err
	}
	if err := validatePassword(req.Password); err != nil {
		return nil, err
	}
	h, err := hash.Password(req.Password)
	if err != nil {
		return nil, err
	}
	return &repository.NewAccount{Email: email, PasswordHash: h, Role: role}, nil
}

// checkEmployee: назначаемый сотрудник должен существовать, работать и иметь нужную должность.
func checkEmployee(ctx context.Context, users repository.IUserRepo, id *int64, position, label string) error {
	if id == nil {
		return nil
	}
	e, err := users.GetEmployee(ctx, *id)
	if errors.Is(err, apperror.ErrNotFound) {
		return apperror.Validation(label + " не найден")
	}
	if err != nil {
		return err
	}
	if e.Position != position || e.Status != model.EmployeeActive {
		return apperror.Validation(label + " должен быть действующим сотрудником с подходящей должностью")
	}
	return nil
}
