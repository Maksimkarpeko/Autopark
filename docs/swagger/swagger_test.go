package swagger

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEmbeddedSpec(t *testing.T) {
	spec, err := files.ReadFile("openapi.yaml")
	if err != nil {
		t.Fatalf("не удалось прочитать спецификацию: %v", err)
	}
	for _, want := range []string{"openapi: 3.0.3", "paths:", "bearerAuth:", "/api/v1/auth/login", "/api/v1/lessons/{kind}"} {
		if !strings.Contains(string(spec), want) {
			t.Errorf("в спецификации нет %q", want)
		}
	}
}

func TestRoutes(t *testing.T) {
	mux := http.NewServeMux()
	Register(mux)

	tests := []struct {
		path       string
		status     int
		contains   string
		contentTyp string
	}{
		{path: "/swagger", status: http.StatusMovedPermanently},
		{path: "/swagger/", status: http.StatusOK, contains: "swagger-ui", contentTyp: "text/html"},
		{path: "/swagger/openapi.yaml", status: http.StatusOK, contains: "openapi: 3.0.3", contentTyp: "application/yaml"},
		{path: "/swagger/swagger-ui.css", status: http.StatusOK},
		{path: "/swagger/swagger-ui-bundle.js", status: http.StatusOK},
		{path: "/swagger/swagger-ui-standalone-preset.js", status: http.StatusOK},
		{path: "/swagger/favicon-32x32.png", status: http.StatusOK},
	}

	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))

			if rec.Code != tc.status {
				t.Fatalf("status = %d, хочется %d", rec.Code, tc.status)
			}
			if tc.contains != "" && !strings.Contains(rec.Body.String(), tc.contains) {
				t.Errorf("тело не содержит %q", tc.contains)
			}
			if tc.contentTyp != "" && !strings.Contains(rec.Header().Get("Content-Type"), tc.contentTyp) {
				t.Errorf("Content-Type = %q, хочется containing %q", rec.Header().Get("Content-Type"), tc.contentTyp)
			}
		})
	}
}
