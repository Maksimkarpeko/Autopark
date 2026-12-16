package service

import (
	"context"
	"math"
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"autoschool/internal/apperror"
	"autoschool/internal/dto"
	"autoschool/internal/model"
	"autoschool/internal/repository"
)

const dateLayout = "2006-01-02"

type IEnrollmentService interface {
	// Кабинет учащегося
	GetMyProfile(ctx context.Context, userID int64) (*dto.StudentProfileResponse, error)
	UpdateMyContacts(ctx context.Context, userID int64, req dto.UpdateContactsRequest) (*dto.StudentProfileResponse, error)
	ListMyDocuments(ctx context.Context, userID int64) ([]dto.DocumentResponse, error)

	// Учащиеся (работа администратора)
	ListStudents(ctx context.Context, q dto.StudentListQuery) (*dto.Page[dto.StudentResponse], error)
	GetStudent(ctx context.Context, id int64) (*dto.StudentResponse, error)
	CreateStudent(ctx context.Context, req dto.CreateStudentRequest) (*dto.StudentResponse, error)
	UpdateStudent(ctx context.Context, id int64, req dto.StudentRequest) (*dto.StudentResponse, error)
	ChangeEnrollment(ctx context.Context, id int64, req dto.EnrollmentRequest) (*dto.StudentResponse, error)
	ExpelStudent(ctx context.Context, id int64) error
	CreateStudentAccount(ctx context.Context, id int64, req dto.AccountRequest) (*dto.StudentResponse, error)

	// Документы
	ListStudentDocuments(ctx context.Context, studentID int64) ([]dto.DocumentResponse, error)
	AddDocument(ctx context.Context, studentID int64, req dto.DocumentRequest) (*dto.DocumentResponse, error)
	UpdateDocument(ctx context.Context, id int64, req dto.DocumentRequest) (*dto.DocumentResponse, error)
	DeleteDocument(ctx context.Context, id int64) error

	// Группы
	ListGroups(ctx context.Context, actor Actor, q dto.GroupListQuery) (*dto.Page[dto.GroupResponse], error)
	GetGroup(ctx context.Context, actor Actor, id int64) (*dto.GroupResponse, error)
	GroupStudents(ctx context.Context, actor Actor, id int64, page, size int) (*dto.Page[dto.StudentResponse], error)
	CreateGroup(ctx context.Context, req dto.GroupRequest) (*dto.GroupResponse, error)
	UpdateGroup(ctx context.Context, id int64, req dto.GroupRequest) (*dto.GroupResponse, error)
	DeleteGroup(ctx context.Context, id int64) error

	// Договоры
	ListStudentContracts(ctx context.Context, studentID int64) ([]dto.ContractResponse, error)
	GetContract(ctx context.Context, id int64) (*dto.ContractResponse, error)
	AddContract(ctx context.Context, studentID int64, req dto.ContractRequest) (*dto.ContractResponse, error)
	UpdateContract(ctx context.Context, id int64, req dto.ContractRequest) (*dto.ContractResponse, error)
	TerminateContract(ctx context.Context, id int64) error
}

type enrollmentService struct {
	students repository.IStudentRepo
	training repository.ITrainingRepo
	users    repository.IUserRepo
}

func NewEnrollmentService(students repository.IStudentRepo, training repository.ITrainingRepo,
	users repository.IUserRepo) IEnrollmentService {
	return &enrollmentService{students: students, training: training, users: users}
}

func (s *enrollmentService) GetMyProfile(ctx context.Context, userID int64) (*dto.StudentProfileResponse, error) {
	row, err := s.students.GetProfileRow(ctx, userID)
	if err != nil {
		return nil, err
	}
	docs, err := s.students.ListDocuments(ctx, row.StudentID)
	if err != nil {
		return nil, err
	}

	// Часы теперь считаются по посещённым занятиям, а не хранятся в карточке
	stats, err := s.students.GetHoursStats(ctx, row.StudentID)
	if err != nil {
		return nil, err
	}
	row.TheoryDone = stats.TheoryHours
	row.DrivingDone = stats.DrivingHours

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	return buildProfile(row, docs, today), nil
}

// buildProfile — «чистая» функция: данные на входе, DTO на выходе, ни базы, ни HTTP.
// Именно такие функции проще всего покрывать тестами (удобно для лабораторной по тестированию).
func buildProfile(r *model.StudentProfileRow, docs []model.Document, today time.Time) *dto.StudentProfileResponse {
	theoryTotal, drivingTotal := deref(r.TheoryTotal), deref(r.DrivingTotal)

	// Процент считаем по сумме часов: (92+38) / (134+56) ≈ 68%
	percent := 0
	if total := theoryTotal + drivingTotal; total > 0 {
		percent = int(math.Round(float64(r.TheoryDone+r.DrivingDone) * 100 / float64(total)))
		percent = min(percent, 100)
	}

	resp := &dto.StudentProfileResponse{
		Card: dto.ProfileCard{
			FullName:       fullName(r.LastName, r.FirstName, r.MiddleName),
			Branch:         r.Branch,
			ContractNumber: r.ContractNumber,
			Group:          r.GroupName,
			Transmission:   r.VehicleTransmission,
			Status:         r.Status,
			PlannedEndDate: r.PlannedEnd,
		},
		Progress: dto.ProfileProgress{
			Percent:      percent,
			TheoryDone:   r.TheoryDone,
			TheoryTotal:  theoryTotal,
			DrivingDone:  r.DrivingDone,
			DrivingTotal: drivingTotal,
		},
		Personal: dto.ProfilePersonal{
			FullName:  fullName(r.LastName, r.FirstName, r.MiddleName),
			BirthDate: r.BirthDate,
			Phone:     r.Phone,
			Email:     r.Email,
			Address:   r.Address,
		},
		Training: dto.ProfileTraining{
			Category:       r.Category,
			PlannedEndDate: r.PlannedEnd,
		},
	}

	// возраст считаем на сервере, в базе его нет
	if r.BirthDate != nil {
		if bd, err := time.Parse(dateLayout, *r.BirthDate); err == nil {
			age := ageOn(bd, today)
			resp.Personal.Age = &age
		}
	}

	// документы: если одного типа несколько — берём последний добавленный
	for _, d := range docs {
		switch d.DocType {
		case model.DocPassport:
			passport := d.Number
			if d.IssuedBy != nil && *d.IssuedBy != "" {
				passport += ", выдан " + *d.IssuedBy
			}
			resp.Personal.Passport = &passport
		case model.DocMedical:
			resp.Personal.Medical = medicalInfo(d, today)
		}
	}

	t := &resp.Training

	if r.ContractNumber != nil {
		t.Contract = &dto.ContractInfo{Number: *r.ContractNumber, Date: r.ContractSignedAt}
		t.Archive = &dto.ArchiveInfo{PackageNumber: r.ArchiveNumber, ConsentsReceived: deref(r.PDNConsent)}
	}
	if r.GroupName != nil {
		t.Group = &dto.GroupInfo{Name: *r.GroupName, Form: r.StudyForm}
	}
	if r.TeacherLast != nil {
		t.Teacher = &dto.TeacherInfo{
			Name: shortName(*r.TeacherLast, deref(r.TeacherFirst), r.TeacherMiddle),
			Room: r.TeacherRoom,
		}
	}
	if r.InstrLast != nil {
		t.Instructor = &dto.InstructorInfo{
			Name:            shortName(*r.InstrLast, deref(r.InstrFirst), r.InstrMiddle),
			ExperienceYears: r.InstrExperience,
		}
	}
	if r.VehiclePlate != nil {
		t.Vehicle = &dto.VehicleInfo{
			Model:        strings.TrimSpace(deref(r.VehicleBrand) + " " + deref(r.VehicleModel)),
			Plate:        *r.VehiclePlate,
			Transmission: r.VehicleTransmission,
			Note:         r.VehicleNote,
		}
	}
	if r.SiteName != nil {
		t.Site = &dto.SiteInfo{Name: *r.SiteName, Address: r.SiteAddress}
	}

	return resp
}

func medicalInfo(d model.Document, today time.Time) *dto.MedicalInfo {
	m := &dto.MedicalInfo{
		Number:     d.Number,
		IssuedAt:   d.IssuedAt,
		ValidUntil: d.ValidUntil,
		Status:     "unknown",
	}
	if d.ValidUntil != nil {
		if vu, err := time.Parse(dateLayout, *d.ValidUntil); err == nil {
			m.Status, m.MonthsLeft = medicalStatus(vu, today)
		}
	}
	return m
}

// medicalStatus: «valid» / «expiring» (осталось ≤ 30 дней) / «expired», и сколько полных месяцев осталось.
func medicalStatus(validUntil, today time.Time) (string, int) {
	if validUntil.Before(today) {
		return "expired", 0
	}
	months := (validUntil.Year()-today.Year())*12 + int(validUntil.Month()-today.Month())
	if validUntil.Day() < today.Day() {
		months--
	}
	months = max(months, 0)

	status := "valid"
	if validUntil.Sub(today) <= 30*24*time.Hour {
		status = "expiring"
	}
	return status, months
}

func ageOn(birth, today time.Time) int {
	age := today.Year() - birth.Year()
	if today.Month() < birth.Month() || (today.Month() == birth.Month() && today.Day() < birth.Day()) {
		age--
	}
	return age
}

// deref разыменовывает указатель; для nil возвращает «нулевое» значение (0, "", false).
func deref[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}

var phoneRe = regexp.MustCompile(`^[0-9+\-() ]{5,30}$`)

func (s *enrollmentService) UpdateMyContacts(ctx context.Context, userID int64, req dto.UpdateContactsRequest) (*dto.StudentProfileResponse, error) {
	req.Phone = strings.TrimSpace(req.Phone)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Address = strings.TrimSpace(req.Address)

	if err := validateContacts(req); err != nil {
		return nil, err
	}

	if err := s.students.UpdateContacts(ctx, userID,
		emptyToNil(req.Phone), emptyToNil(req.Email), emptyToNil(req.Address)); err != nil {
		return nil, err
	}
	// Возвращаем свежий профиль: фронт сразу перерисует экран без лишнего запроса.
	return s.GetMyProfile(ctx, userID)
}

func (s *enrollmentService) ListMyDocuments(ctx context.Context, userID int64) ([]dto.DocumentResponse, error) {
	studentID, err := s.students.GetStudentID(ctx, userID)
	if err != nil {
		return nil, err
	}
	docs, err := s.students.ListDocuments(ctx, studentID)
	if err != nil {
		return nil, err
	}

	// make(..., 0, ...) вместо nil: в JSON будет [] , а не null — фронту проще
	out := make([]dto.DocumentResponse, 0, len(docs))
	for _, d := range docs {
		out = append(out, dto.DocumentResponse{
			ID: d.ID, Type: d.DocType, Number: d.Number,
			IssuedAt: d.IssuedAt, IssuedBy: d.IssuedBy, ValidUntil: d.ValidUntil,
		})
	}
	return out, nil
}

func validateContacts(req dto.UpdateContactsRequest) error {
	if req.Phone != "" && !phoneRe.MatchString(req.Phone) {
		return apperror.Validation("Некорректный номер телефона")
	}
	if req.Email != "" {
		if addr, err := mail.ParseAddress(req.Email); err != nil || addr.Address != req.Email {
			return apperror.Validation("Некорректный email")
		}
	}
	if utf8.RuneCountInString(req.Address) > 255 {
		return apperror.Validation("Адрес слишком длинный (максимум 255 символов)")
	}
	return nil
}

// emptyToNil: пустая строка → NULL в базе.
func emptyToNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
