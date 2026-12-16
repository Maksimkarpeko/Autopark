package response

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"autoschool/internal/apperror"
)

type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// JSON отправляет любой объект как JSON с нужным статусом.
func JSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if data != nil {
		if err := json.NewEncoder(w).Encode(data); err != nil {
			log.Printf("ошибка записи ответа: %v", err)
		}
	}
}

// Error отправляет ошибку в едином формате {"error": {...}}.
func Error(w http.ResponseWriter, status int, code, message string) {
	JSON(w, status, errorBody{errorDetail{code, message}})
}

// FromError понимает наши apperror; всё остальное считает внутренней ошибкой (500)
// и пишет подробности только в лог, а клиенту отдаёт общий текст.
func FromError(w http.ResponseWriter, err error) {
	var appErr *apperror.Error
	if errors.As(err, &appErr) {
		Error(w, appErr.Status, appErr.Code, appErr.Message)
		return
	}
	log.Printf("внутренняя ошибка: %v", err)
	Error(w, http.StatusInternalServerError, "INTERNAL", "Внутренняя ошибка сервера")
}
