package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRequireProjectAccess(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		header     string
		authStatus int
		authBody   string
		wantStatus int
	}{
		{"missing header", "", 200, `{"id":"p1"}`, 401},
		{"valid token", "Bearer good", 200, `{"id":"p1"}`, 200},
		{"valid API key", "ApiKey vrtx_good", 200, `{"id":"p1"}`, 200},
		{"rejected token", "Bearer bad", 401, `{}`, 401},
		{"someone else's project", "Bearer good", 404, `{}`, 404},
		{"forbidden", "Bearer good", 403, `{}`, 404},
		{"auth service error", "Bearer good", 500, `{}`, 503},
		{"mismatched project", "Bearer good", 200, `{"id":"p2"}`, 503},
		{"unreadable response", "Bearer good", 200, `nope`, 503},
		{"redirect", "Bearer good", 302, ``, 503},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v1/projects/p1" {
					t.Errorf("auth service path = %q", r.URL.Path)
				}
				if got := r.Header.Get("Authorization"); got != tt.header {
					t.Errorf("forwarded header = %q, want %q", got, tt.header)
				}
				w.WriteHeader(tt.authStatus)
				w.Write([]byte(tt.authBody))
			}))
			defer auth.Close()

			status, reached := call(auth.URL, tt.header)
			if status != tt.wantStatus {
				t.Errorf("status = %d, want %d", status, tt.wantStatus)
			}
			if reached != (tt.wantStatus == 200) {
				t.Errorf("handler reached = %v", reached)
			}
		})
	}
}

func TestRequireProjectAccessAuthServiceDown(t *testing.T) {
	gin.SetMode(gin.TestMode)
	auth := httptest.NewServer(http.NotFoundHandler())
	auth.Close()

	if status, reached := call(auth.URL, "Bearer good"); status != 503 || reached {
		t.Errorf("status = %d, handler reached = %v; want 503, false", status, reached)
	}
}

func call(authURL, header string) (status int, reached bool) {
	router := gin.New()
	router.GET("/v1/projects/:project_id/resources/databases", RequireProjectAccess(authURL), func(c *gin.Context) {
		reached = true
		c.Status(200)
	})
	req := httptest.NewRequest(http.MethodGet, "/v1/projects/p1/resources/databases", nil)
	if header != "" {
		req.Header.Set("Authorization", header)
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w.Code, reached
}
