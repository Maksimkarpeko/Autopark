package service

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"autoschool/internal/apperror"
	"autoschool/internal/dto"
	"autoschool/internal/model"
	"autoschool/internal/repository"
	"autoschool/pkg/hash"
	"autoschool/pkg/jwtutil"
)

const (
	defaultTTL  = 24 * time.Hour      // обычный вход
	rememberTTL = 30 * 24 * time.Hour // «Запомнить меня»
)

type IAuthService interface {
	Register(ctx context.Context, req dto.RegisterRequest) (*dto.AuthResponse, error)
	Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error)
	Me(ctx context.Context, userID int64) (*dto.UserInfo, error)
}

type authService struct {
	users repository.IUserRepo
	jwt   *jwtutil.Manager
}

func NewAuthService(users repository.IUserRepo, jwt *jwtutil.Manager) IAuthService {
	return &authService{users: users, jwt: jwt}
}

func (s *authService) Register(ctx context.Context, req dto.RegisterRequest) (*dto.AuthResponse, error) {
	req.FirstName = strings.TrimSpace(req.FirstName)
	req.LastName = strings.TrimSpace(req.LastName)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	if err := validateRegister(req); err != nil {
		return nil, err
	}

	passHash, err := hash.Password(req.Password)
	if err != nil {
		return nil, err
	}

	id, err := s.users.CreateStudentUser(ctx, req.Email, passHash, req.FirstName, req.LastName)
	if err != nil {
		return nil, err
	}

	u := &model.UserWithName{
		User:      model.User{ID: id, Email: req.Email, Role: model.RoleStudent},
		LastName:  req.LastName,
		FirstName: req.FirstName,
	}
	return s.issueToken(u, false)
}

func (s *authService) Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))

	u, err := s.users.FindByEmail(ctx, email)
	if errors.Is(err, apperror.ErrNotFound) {
		// Одинаковый ответ для «нет такого email» и «неверный пароль»,
		// чтобы нельзя было перебором узнать, кто у нас зарегистрирован.
		return nil, apperror.ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}

	if !hash.Check(u.PasswordHash, req.Password) {
		return nil, apperror.ErrInvalidCredentials
	}
	if u.Status == model.UserBlocked {
		return nil, apperror.ErrAccountBlocked
	}
	return s.issueToken(u, req.RememberMe)
}

func (s *authService) Me(ctx context.Context, userID int64) (*dto.UserInfo, error) {
	u, err := s.users.FindByID(ctx, userID)
	if errors.Is(err, apperror.ErrNotFound) {
		return nil, apperror.ErrUnauthorized // токен есть, а пользователя уже удалили
	}
	if u.Status == model.UserBlocked {
		return nil, apperror.ErrUnauthorized
	}
	if err != nil {
		return nil, err
	}
	info := toUserInfo(u)
	return &info, nil
}

func (s *authService) issueToken(u *model.UserWithName, remember bool) (*dto.AuthResponse, error) {
	ttl := defaultTTL
	if remember {
		ttl = rememberTTL
	}
	token, exp, err := s.jwt.Generate(u.ID, u.Role, ttl)
	if err != nil {
		return nil, err
	}
	return &dto.AuthResponse{Token: token, ExpiresAt: exp, User: toUserInfo(u)}, nil
}

func validateRegister(req dto.RegisterRequest) error {
	if req.FirstName == "" || req.LastName == "" {
		return apperror.Validation("Укажите имя и фамилию")
	}
	if utf8.RuneCountInString(req.FirstName) > 100 || utf8.RuneCountInString(req.LastName) > 100 {
		return apperror.Validation("Имя и фамилия слишком длинные")
	}
	if addr, err := mail.ParseAddress(req.Email); err != nil || addr.Address != req.Email {
		return apperror.Validation("Некорректный email")
	}
	if utf8.RuneCountInString(req.Password) < 8 {
		return apperror.Validation("Пароль должен содержать не менее 8 символов")
	}
	if len(req.Password) > 72 { // ограничение bcrypt: длиннее 72 байт он не учитывает
		return apperror.Validation("Пароль слишком длинный (максимум 72 байта)")
	}
	return nil
}

// toUserInfo собирает «Смирнов А. В.» и «СА» для шапки.
func toUserInfo(u *model.UserWithName) dto.UserInfo {
	info := dto.UserInfo{ID: u.ID, Email: u.Email, Role: u.Role}

	if u.LastName == "" { // у пользователя нет карточки (например, служебный админ)
		info.ShortName = u.Email
		info.Initials = firstRune(u.Email)
		return info
	}

	parts := []string{u.LastName}
	if f := firstRune(u.FirstName); f != "" {
		parts = append(parts, f+".")
	}
	if u.MiddleName != nil {
		if m := firstRune(*u.MiddleName); m != "" {
			parts = append(parts, m+".")
		}
	}
	info.ShortName = strings.Join(parts, " ")
	info.Initials = firstRune(u.LastName) + firstRune(u.FirstName)
	return info
}

func firstRune(s string) string {
	for _, r := range s {
		return strings.ToUpper(string(r))
	}
	return ""
}
