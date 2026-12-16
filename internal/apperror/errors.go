package apperror

import "net/http"

// Error — ошибка, которую можно показать клиенту:
// HTTP-статус + машинный код (для фронта) + текст (для человека).
type Error struct {
	Status  int
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Message }

var (
	ErrInvalidCredentials = &Error{http.StatusUnauthorized, "INVALID_CREDENTIALS", "Неверный email или пароль"}
	ErrEmailTaken         = &Error{http.StatusConflict, "EMAIL_TAKEN", "Этот email уже зарегистрирован"}
	ErrUnauthorized       = &Error{http.StatusUnauthorized, "UNAUTHORIZED", "Требуется авторизация"}
	ErrForbidden          = &Error{http.StatusForbidden, "FORBIDDEN", "Недостаточно прав"}
	ErrNotFound           = &Error{http.StatusNotFound, "NOT_FOUND", "Не найдено"}
	ErrAccountBlocked     = &Error{http.StatusForbidden, "ACCOUNT_BLOCKED", "Учётная запись заблокирована"}
	ErrHasPlannedLessons  = &Error{http.StatusConflict, "HAS_PLANNED_LESSONS",
		"У сотрудника есть запланированные занятия: сначала перенесите или отмените их"}
	ErrSelfAction = &Error{http.StatusConflict, "SELF_ACTION",
		"Нельзя увольнять или менять должность самому себе"}
	ErrAccountExists  = &Error{http.StatusConflict, "ACCOUNT_EXISTS", "У этого пользователя уже есть учётная запись"}
	ErrGroupInUse     = &Error{http.StatusConflict, "GROUP_IN_USE", "Нельзя удалить группу: в ней есть учащиеся, занятия или экзамены"}
	ErrGroupNameTaken = &Error{http.StatusConflict, "GROUP_NAME_TAKEN", "Группа с таким названием уже существует"}
	ErrBadReference   = &Error{http.StatusBadRequest, "BAD_REFERENCE",
		"Указана несуществующая связанная запись (группа, инструктор, автомобиль или площадка)"}
	ErrPlateTaken          = &Error{http.StatusConflict, "PLATE_TAKEN", "Автомобиль с таким номером уже есть"}
	ErrContractNumberTaken = &Error{http.StatusConflict, "CONTRACT_NUMBER_TAKEN", "Договор с таким номером уже существует"}
	ErrVehicleBusy         = &Error{http.StatusConflict, "VEHICLE_BUSY",
		"Автомобиль закреплён за запланированными занятиями или учащимися: сначала перенесите их"}
	ErrSiteInUse = &Error{http.StatusConflict, "SITE_IN_USE",
		"Нельзя удалить площадку: она используется группами или занятиями"}
	ErrLessonNotEditable = &Error{http.StatusConflict, "LESSON_NOT_EDITABLE",
		"Занятие уже проведено или отменено: изменить его нельзя"}
)

func Validation(msg string) *Error {
	return &Error{http.StatusBadRequest, "VALIDATION_ERROR", msg}
}

// Conflict — 409 со своим кодом и текстом (например, пересечение в расписании).
func Conflict(code, msg string) *Error {
	return &Error{http.StatusConflict, code, msg}
}
