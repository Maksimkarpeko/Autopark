package handler

import (
	"autoschool/internal/middleware"
	"autoschool/internal/service"
	"encoding/json"
	"net/http"
	"strconv"

	"autoschool/internal/apperror"
	"autoschool/pkg/response"
)

// decodeJSON читает тело запроса в структуру. При ошибке сам отвечает 400 и возвращает false.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // не больше 1 МБ
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		response.FromError(w, apperror.Validation("Некорректный JSON в теле запроса"))
		return false
	}
	return true
}

// pathID достаёт {id} из пути. При ошибке сам отвечает 400 и возвращает false.
func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		response.FromError(w, apperror.Validation("Некорректный id"))
		return 0, false
	}
	return id, true
}

// queryInt читает числовой параметр из строки запроса (0, если его нет или он неверный).
func queryInt(r *http.Request, key string) int {
	n, _ := strconv.Atoi(r.URL.Query().Get(key))
	return n
}
func actorFrom(r *http.Request) service.Actor {
	return service.Actor{UserID: middleware.UserID(r.Context()), Role: middleware.Role(r.Context())}
}
