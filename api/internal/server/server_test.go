package server

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"dfipam/api/internal/auth"
	"dfipam/api/internal/modules/signin"

	"github.com/gin-gonic/gin"
)

// stubSessions signs in the cookie "good" with the given permissions, and
// nobody else.
type stubSessions struct{ permissions map[string]bool }

func (s stubSessions) Resolve(_ context.Context, token string) (*auth.Principal, error) {
	if token != "good" {
		return nil, auth.ErrNoSession
	}
	return &auth.Principal{UserID: "u", Permissions: s.permissions}, nil
}

func engine(perms map[string]bool) (*gin.Engine, *auth.Guard) {
	gin.SetMode(gin.TestMode)
	return New(Deps{Sessions: stubSessions{perms}, SignIn: signin.New(nil, nil, &auth.Sessions{}, "http://localhost")})
}

// Fails when a route is added without going through the permission guard.
func TestEveryRouteIsGuarded(t *testing.T) {
	r, guard := engine(nil)
	public := map[string]bool{"GET /health": true, "GET /ready": true}
	for _, p := range signin.Paths {
		public[p] = true
	}
	for _, route := range r.Routes() {
		key := route.Method + " " + route.Path
		if !public[key] && !guard.Registered[key] {
			t.Errorf("unguarded route: %s", key)
		}
	}
}

// Fails when a route is added without documenting it in the API contract.
func TestEveryRouteIsInOpenAPI(t *testing.T) {
	raw, err := os.ReadFile("../../openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	blocks := map[string]string{}
	current := ""
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, "  /") {
			current = strings.TrimSuffix(strings.TrimSpace(line), ":")
			continue
		}
		if line != "" && !strings.HasPrefix(line, " ") {
			current = ""
		}
		if current != "" {
			blocks[current] += line + "\n"
		}
	}
	_, guard := engine(nil)
	for key := range guard.Registered {
		method, path, _ := strings.Cut(key, " ")
		path = strings.TrimPrefix(path, "/api/v1")
		path = regexp.MustCompile(`:(\w+)`).ReplaceAllString(path, "{$1}")
		if !strings.Contains(blocks[path], strings.ToLower(method)+":") {
			t.Errorf("not in openapi.yaml: %s %s", method, path)
		}
	}
}

func TestRequestsWithoutSessionAreRejected(t *testing.T) {
	r, _ := engine(nil)
	for i, route := range r.Routes() {
		if !strings.HasPrefix(route.Path, "/api/") || slices.Contains(signin.Paths, route.Method+" "+route.Path) {
			continue
		}
		w := httptest.NewRecorder()
		req := httptest.NewRequest(route.Method, strings.ReplaceAll(route.Path, ":id", "x"), nil)
		// One client per route, so the rate limiter doesn't answer before auth does.
		req.RemoteAddr = fmt.Sprintf("10.0.%d.%d:1234", i/250, i%250+1)
		r.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s %s: got %d", route.Method, route.Path, w.Code)
		}
	}
}

func TestMissingPermissionIsForbidden(t *testing.T) {
	r, guard := engine(map[string]bool{})
	guard.Handle(http.MethodGet, "/probe", func(c *gin.Context) { c.Status(http.StatusOK) }, auth.InventoryView)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/probe", nil)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookiePlain, Value: "good"})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), `"FORBIDDEN"`) {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
	if w.Header().Get("X-Correlation-ID") == "" {
		t.Error("missing correlation ID")
	}
}

func TestGuardRefusesRoutesWithoutPermission(t *testing.T) {
	_, guard := engine(nil)
	defer func() {
		if recover() == nil {
			t.Fatal("a route with no permission was accepted")
		}
	}()
	guard.Handle(http.MethodGet, "/open", func(*gin.Context) {})
}

func TestCORS(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r, _ := New(Deps{Sessions: stubSessions{}, Origins: []string{"http://localhost:5173"}})
	preflight := func(origin string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/me", nil)
		req.Header.Set("Origin", origin)
		req.Header.Set("Access-Control-Request-Method", "POST")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	ok := preflight("http://localhost:5173")
	if ok.Code != http.StatusNoContent || ok.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5173" ||
		!strings.Contains(ok.Header().Get("Access-Control-Allow-Headers"), "X-Requested-With") {
		t.Fatalf("allowed origin: %d %v", ok.Code, ok.Header())
	}
	if got := preflight("https://evil.example").Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("unknown origin was allowed: %q", got)
	}
}

func TestSecurityHeaders(t *testing.T) {
	r, _ := engine(nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
	if w.Code != http.StatusOK || w.Header().Get("X-Content-Type-Options") != "nosniff" ||
		w.Header().Get("X-Frame-Options") != "DENY" || w.Header().Get("Permissions-Policy") == "" {
		t.Fatalf("got %d %v", w.Code, w.Header())
	}
}

// A session cookie can't make a change without the safety header, so another
// site can't use it through a hidden form.
func TestCookieChangesNeedTheCSRFHeader(t *testing.T) {
	r, _ := engine(map[string]bool{"inventory:edit": true})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/devices", strings.NewReader(`{}`))
	req.AddCookie(&http.Cookie{Name: auth.SessionCookiePlain, Value: "good"})
	req.RemoteAddr = "10.200.0.1:1234"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), "CSRF") {
		t.Fatalf("got %d %s", w.Code, w.Body.String())
	}
}
