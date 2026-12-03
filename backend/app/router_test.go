package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestCORS confere o middleware que o frontend vai depender: origem liberada
// recebe os headers, origem de fora não recebe nada.
func TestCORS(t *testing.T) {
	t.Parallel()

	const allowedOrigin = "https://parmalt.pages.dev"

	cases := []struct {
		name   string
		method string
		// origin é o header Origin da requisição; vazio é não mandar.
		origin string
		// wantStatus é o status esperado da resposta.
		wantStatus int
		// wantAllowOrigin é o Access-Control-Allow-Origin esperado; vazio
		// significa que a resposta não pode trazer o header.
		wantAllowOrigin string
	}{
		{
			name:            "Should allow a configured origin",
			method:          http.MethodGet,
			origin:          allowedOrigin,
			wantStatus:      http.StatusOK,
			wantAllowOrigin: allowedOrigin,
		},
		{
			name:       "Should not answer an origin outside the list",
			method:     http.MethodGet,
			origin:     "https://nao-e-nosso.com",
			wantStatus: http.StatusOK,
		},
		{
			name:       "Should pass a request without Origin straight through",
			method:     http.MethodGet,
			wantStatus: http.StatusOK,
		},
		{
			// O preflight não chega no handler: ele só pergunta o que é
			// permitido e para no middleware.
			name:            "Should answer the preflight with 204",
			method:          http.MethodOptions,
			origin:          allowedOrigin,
			wantStatus:      http.StatusNoContent,
			wantAllowOrigin: allowedOrigin,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var reached bool
			handler := cors([]string{allowedOrigin})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				reached = true
				w.WriteHeader(http.StatusOK)
			}))

			req := httptest.NewRequest(tc.method, "/api/v1/groups", nil)
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("want %d, got %d", tc.wantStatus, rec.Code)
			}
			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != tc.wantAllowOrigin {
				t.Fatalf("want Access-Control-Allow-Origin %q, got %q", tc.wantAllowOrigin, got)
			}

			wantReached := tc.method != http.MethodOptions
			if reached != wantReached {
				t.Fatalf("want the handler reached=%v, got %v", wantReached, reached)
			}

			if tc.wantAllowOrigin == "" {
				return
			}

			// O token do resultado vai em header: sem ele liberado, a tela de
			// resultado não funciona no navegador.
			allowed := rec.Header().Get("Access-Control-Allow-Headers")
			if !strings.Contains(allowed, "X-Result-Token") {
				t.Fatalf("X-Result-Token is not allowed: %q", allowed)
			}
		})
	}
}
