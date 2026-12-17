package web

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"

	"github.com/thearchitectit/guardrail-mcp/internal/config"
)

// This file pins the auth contract for the read routes named in the 2026-12-15
// LAB-HOST-5 canary finding: GET /api/rules and GET /api/projects return 200 with no
// credential and with an invalid credential. That is the declared, current
// posture (Spec 12 Sec. 3.1/3.2: public read-only browsing), not a bypass.
// Tightening the set to `authenticated` is the owner decision recorded in
// Spec 12 Sec. 7 and remains unimplemented.
//
// The tests drive the real APIKeyAuth middleware through an Echo router, so a
// change that moved these routes to `authenticated`, or that let an invalid
// credential accidentally authenticate a request, fails here rather than only
// in the classifier unit tests.

// publicReadChain builds a router with the real auth middleware and stub
// handlers, so a 200 means the auth boundary admitted the request (no database
// or store is required).
func publicReadChain(cfg *config.Config, seenPrincipal *string) *echo.Echo {
	e := echo.New()
	e.Use(APIKeyAuth(cfg, nil))

	handler := func(c echo.Context) error {
		if p, ok := c.Get("principal_id").(string); ok {
			*seenPrincipal = p
		}
		return c.NoContent(http.StatusOK)
	}

	e.GET("/api/rules", handler)
	e.GET("/api/rules/:id", handler)
	e.GET("/api/rules/sync/status", handler)
	e.GET("/api/projects", handler)
	e.GET("/api/projects/:id", handler)

	e.POST("/api/rules", handler)
	e.PUT("/api/rules/:id", handler)
	e.POST("/api/projects", handler)
	e.PUT("/api/projects/:id", handler)
	return e
}

// TestPublicReadRoutesIgnoreMissingAndInvalidCredentials is the canary
// reproduction as a contract test: the affected GETs are public, so a missing,
// invalid, or valid Authorization header all produce the same anonymous
// response, and no principal is attached to the request.
func TestPublicReadRoutesIgnoreMissingAndInvalidCredentials(t *testing.T) {
	cfg := registryConfig(t, "registered-secret", "principal-alpha")
	reads := []string{
		"/api/rules",
		"/api/rules/550e8400-e29b-41d4-a716-446655440001",
		"/api/rules/sync/status",
		"/api/projects",
		"/api/projects/550e8400-e29b-41d4-a716-446655440003",
	}

	for _, path := range reads {
		for _, credential := range []string{"", "definitely-not-a-key", "registered-secret"} {
			t.Run(path+" credential="+credentialName(credential), func(t *testing.T) {
				var principal string
				e := publicReadChain(cfg, &principal)

				req := httptest.NewRequest(http.MethodGet, path, nil)
				if credential != "" {
					req.Header.Set("Authorization", "Bearer "+credential)
				}
				rec := httptest.NewRecorder()
				e.ServeHTTP(rec, req)

				if rec.Code != http.StatusOK {
					t.Fatalf("GET %s with %s: got %d, want 200 (declared public read)",
						path, credentialName(credential), rec.Code)
				}
				if principal != "" {
					t.Fatalf("GET %s with %s: principal %q attached; a public read must not authenticate",
						path, credentialName(credential), principal)
				}
			})
		}
	}
}

// TestPublicResourceMutationsStillRequireCredentials is the negative control
// for the same resources: only GET is public. A mutation with no credential or
// an unregistered credential is denied, and a registered credential is
// authorized, so the public read contract did not widen the mutation surface.
func TestPublicResourceMutationsStillRequireCredentials(t *testing.T) {
	cfg := registryConfig(t, "registered-secret", "principal-alpha")
	mutations := []struct {
		method, path string
	}{
		{http.MethodPost, "/api/rules"},
		{http.MethodPut, "/api/rules/550e8400-e29b-41d4-a716-446655440001"},
		{http.MethodPost, "/api/projects"},
		{http.MethodPut, "/api/projects/550e8400-e29b-41d4-a716-446655440003"},
	}

	for _, tc := range mutations {
		for _, credential := range []string{"", "definitely-not-a-key"} {
			t.Run(tc.method+" "+tc.path+" credential="+credentialName(credential), func(t *testing.T) {
				var principal string
				e := publicReadChain(cfg, &principal)

				req := httptest.NewRequest(tc.method, tc.path, nil)
				if credential != "" {
					req.Header.Set("Authorization", "Bearer "+credential)
				}
				rec := httptest.NewRecorder()
				e.ServeHTTP(rec, req)

				if rec.Code != http.StatusUnauthorized {
					t.Fatalf("%s %s with %s: got %d, want 401",
						tc.method, tc.path, credentialName(credential), rec.Code)
				}
				if principal != "" {
					t.Fatalf("%s %s denied but attached principal %q", tc.method, tc.path, principal)
				}
			})
		}

		t.Run(tc.method+" "+tc.path+" registered credential", func(t *testing.T) {
			var principal string
			e := publicReadChain(cfg, &principal)

			req := httptest.NewRequest(tc.method, tc.path, nil)
			req.Header.Set("Authorization", "Bearer registered-secret")
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("%s %s with a registered credential: got %d, want 200",
					tc.method, tc.path, rec.Code)
			}
			if principal != "principal-alpha" {
				t.Fatalf("%s %s: principal = %q, want principal-alpha", tc.method, tc.path, principal)
			}
		})
	}
}

// TestPublicReadContractThroughShippedRouteTable repeats the canary requests
// through registerRoutes + APIKeyAuth in production order. The handlers need a
// live store, so the assertion is only that the auth middleware does not answer
// 401: a panic or store error after the auth boundary is a pass for this test.
func TestPublicReadContractThroughShippedRouteTable(t *testing.T) {
	e := r1909Chain(t)

	registered := map[string]bool{}
	for _, r := range e.Routes() {
		registered[r.Method+" "+r.Path] = true
	}
	for _, path := range []string{"/api/rules", "/api/projects"} {
		if !registered[http.MethodGet+" "+path] {
			t.Fatalf("GET %s is not registered in the shipped route table; the assertion would be vacuous", path)
		}
	}

	for _, path := range []string{"/api/rules", "/api/projects"} {
		for _, credential := range []string{"", "definitely-not-a-key"} {
			t.Run(path+" credential="+credentialName(credential), func(t *testing.T) {
				req := httptest.NewRequest(http.MethodGet, path, nil)
				if credential != "" {
					req.Header.Set("Authorization", "Bearer "+credential)
				}
				rec := httptest.NewRecorder()
				func() {
					defer func() { _ = recover() }() // handler may deref a nil store past auth
					e.ServeHTTP(rec, req)
				}()

				if rec.Code == http.StatusUnauthorized {
					t.Fatalf("GET %s with %s: got 401; the route is declared public and must clear the auth boundary",
						path, credentialName(credential))
				}
			})
		}
	}
}

func credentialName(credential string) string {
	switch credential {
	case "":
		return "no credential"
	case "registered-secret":
		return "registered credential"
	default:
		return "invalid credential"
	}
}
