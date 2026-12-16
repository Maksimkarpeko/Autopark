package middleware

import "net/http"

// CORS разрешает фронту (с другого адреса/порта) обращаться к API.
// Токен передаётся в заголовке, а не в cookie, поэтому "*" для разработки допустим.
// Перед защитой лучше заменить "*" на конкретный адрес фронта.
func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Access-Control-Allow-Origin", "*")
		h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")

		// Браузер перед «настоящим» запросом шлёт пробный OPTIONS — отвечаем сразу.
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
