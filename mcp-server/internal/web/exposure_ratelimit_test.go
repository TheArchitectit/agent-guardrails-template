package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/thearchitectit/guardrail-mcp/internal/config"
)

// denyAllLimiter refuses every request it is asked about, so a request that
// reaches it is rate limited and a request that does not was exempted before
// the limiter ran.
type denyAllLimiter struct{ calls int }

func (d *denyAllLimiter) Allow(context.Context, string, int) bool {
	d.calls++
	return false
}

// TestExposureRegistryIsTheRateLimitSkipSource is the rate limit leg of the
// single-registry check (NEXT-407). The auth leg is
// TestExposureRegistryIsTheSingleSkipSource. For every registered route the
// limiter must be bypassed exactly when the registry classifies the route
// public, and consulted (here: denied with 429) otherwise.
//
// CORS is not a third reader of the registry: it is a global middleware driven
// by CORS_ALLOWED_ORIGINS, and its only route-aware part is
// declaredPreflightOnly (preflight_test.go). That is recorded, not asserted
// here.
func TestExposureRegistryIsTheRateLimitSkipSource(t *testing.T) {
	cfg := &config.Config{MCPAPIKey: "secret-key", IDEAPIKey: "ide-key", WebEnabled: true}
	e := registryServer(t)
	routes := e.Routes()
	if len(routes) == 0 {
		t.Fatal("no routes registered; the enumeration is vacuous")
	}

	checkedPublic, checkedLimited := 0, 0
	for _, r := range routes {
		lim := &denyAllLimiter{}
		mw := RateLimitMiddleware(lim, cfg)(func(c echo.Context) error {
			return c.NoContent(http.StatusOK)
		})
		req := httptest.NewRequest(r.Method, r.Path, nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)
		c.SetPath(r.Path)

		code := http.StatusOK
		if err := mw(c); err != nil {
			code = echoStatus(err)
		}

		switch ExposureForConfig(cfg, r.Method, r.Path, r.Path) {
		case ExposurePublic:
			checkedPublic++
			if lim.calls != 0 || code == http.StatusTooManyRequests {
				t.Errorf("%s %s: registry says public but the rate limiter was applied (calls=%d code=%d)", r.Method, r.Path, lim.calls, code)
			}
		default:
			checkedLimited++
			if lim.calls == 0 || code != http.StatusTooManyRequests {
				t.Errorf("%s %s: registry says authenticated but the rate limiter was skipped (calls=%d code=%d)", r.Method, r.Path, lim.calls, code)
			}
		}
	}
	if checkedPublic == 0 || checkedLimited == 0 {
		t.Fatalf("vacuous check: public=%d limited=%d; both sets must be non-empty", checkedPublic, checkedLimited)
	}
}
