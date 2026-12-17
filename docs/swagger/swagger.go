// Package swagger раздаёт встроенную интерактивную документацию API.
//
// Спецификация OpenAPI 3.0 лежит рядом в openapi.yaml, ассеты Swagger UI —
// в каталоге ui. Всё встраивается в бинарник через go:embed, поэтому
// документация работает без доступа к интернету и без внешних файлов.
package swagger

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed openapi.yaml ui
var files embed.FS

// Register монтирует документацию на /swagger:
//
//	/swagger/              — интерактивный Swagger UI
//	/swagger/openapi.yaml  — спецификация OpenAPI 3.0
func Register(mux *http.ServeMux) {
	ui, err := fs.Sub(files, "ui")
	if err != nil {
		panic(err) // ошибка возможна только при опечатке в go:embed
	}
	uiFiles := http.FileServer(http.FS(ui))

	mux.HandleFunc("GET /swagger", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/swagger/", http.StatusMovedPermanently)
	})

	// Более конкретный путь, чем "/swagger/", поэтому ServeMux выберет его.
	mux.HandleFunc("GET /swagger/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		spec, err := files.ReadFile("openapi.yaml")
		if err != nil {
			http.Error(w, "спецификация не найдена", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
		_, _ = w.Write(spec)
	})

	mux.Handle("GET /swagger/", http.StripPrefix("/swagger/", uiFiles))
}
