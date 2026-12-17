// Package mutationkill is a hermetic mutation-kill harness for the Phase 0
// security matrix (Spec 19 R19-04).
//
// It proves the negative suites actually detect a control bypass: for each
// mutation it copies the module to a scratch directory, confirms the real
// negative suite PASSES against the protected source, deterministically
// injects a bypass into the copy, and then requires the same suite to FAIL.
// A suite that still passes against an injected bypass is reported as a failed
// mutation kill.
//
// The scratch copy guarantees the protected tree is never left mutated: the
// fixture lifecycle required by R19-04 ("restored before publishing PASS") is
// satisfied structurally, because the mutation never touches the working tree.
package mutationkill

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const modulePath = "github.com/thearchitectit/guardrail-mcp"

// mutationCase describes one deterministic injected bypass and the existing
// negative suite that must detect it.
type mutationCase struct {
	name string
	// file is the module-relative source file holding the control.
	file string
	// old must occur exactly once in file; it is replaced by new.
	old string
	new string
	// pkg and testRegex select the existing negative suite.
	pkg       string
	testRegex string
}

var mutationCases = []mutationCase{
	{
		name: "webhook-ssrf-guard-always-permits",
		file: "internal/mcp/tools_notifications.go",
		old: `func checkWebhookIP(ip net.IP, host string) error {
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return fmt.Errorf("refusing webhook to non-public address %s for host %q", ip, host)
	}
	// The same reviewed range policy the delivery-time dial guard uses: a
	// configuration-time answer and a delivery-time answer must be classified
	// identically, or a URL accepted here could be refused there (or worse, the
	// reverse).
	if err := notifications.ClassifyWebhookAddr(addr); err != nil {
		return fmt.Errorf("refusing webhook to non-public address %s for host %q: %v", ip, host, err)
	}
	return nil
}`,
		new: `func checkWebhookIP(ip net.IP, host string) error {
	_ = ip
	_ = host
	return nil
}`,
		pkg:       "./internal/mcp",
		testRegex: "^TestValidateWebhookURL$",
	},
	{
		name: "webhook-egress-policy-always-permits",
		file: "internal/notifications/egress_policy.go",
		old: `	for _, d := range deniedWebhookPrefixes {
		if d.prefix.Contains(addr) {
			return deny("refusing webhook delivery to %s (%s)", addr, d.label)
		}
	}`,
		new:       `	_ = deniedWebhookPrefixes`,
		pkg:       "./internal/notifications",
		testRegex: "^TestClassifyWebhookAddrDeniesSpecialPurposeAndAllowsPublic$",
	},
	{
		name: "registry-failclosed-swallows-load-error",
		file: "internal/auth/registry.go",
		old: `	records, err := readRecords(inlineJSON, filePath)
	if err != nil {
		return nil, err
	}
	return New(verifierKey, records)`,
		new: `	records, _ := readRecords(inlineJSON, filePath)
	return New(verifierKey, records)`,
		pkg:       "./internal/auth",
		testRegex: "^TestLoadFromSourcesConfiguredInvalidFailsClosed$",
	},
	{
		name: "auth-bypass-always-permits",
		file: "internal/auth/authz.go",
		old: `func Decide(c Caller, a ActionRequest) Decision {
	// Authenticated: caller must carry a principal and credential ID.
	if c.PrincipalID == "" || c.CredentialID == "" {
		return Decision{Allow: false, Reason: "missing authenticated principal", Code: ReasonUnauthenticated}
	}`,
		new: `func Decide(c Caller, a ActionRequest) Decision {
	return Decision{Allow: true, Reason: ReasonAllowed, Code: ReasonAllowed}
	// Authenticated: caller must carry a principal and credential ID.
	if c.PrincipalID == "" || c.CredentialID == "" {
		return Decision{Allow: false, Reason: "missing authenticated principal", Code: ReasonUnauthenticated}
	}`,
		pkg:       "./internal/auth",
		testRegex: "^TestDecideScopeRoleResourceIntersection$",
	},
	{
		name: "mcp-authz-tools-call-always-authorizes",
		file: "internal/mcp/server.go",
		old: `func (s *MCPServer) authorizeToolCall(ctx context.Context, name string, args map[string]interface{}) *mcp.CallToolResult {
	caller, ok := callerFromContext(ctx)`,
		new: `func (s *MCPServer) authorizeToolCall(ctx context.Context, name string, args map[string]interface{}) *mcp.CallToolResult {
	_, _ = ctx, args
	return nil
}

func (s *MCPServer) authorizeToolCallDisabled(ctx context.Context, name string, args map[string]interface{}) *mcp.CallToolResult {
	caller, ok := callerFromContext(ctx)`,
		pkg:       "./internal/mcp",
		testRegex: "^TestStreamableHTTPToolsCallAuthorizesAndDenies$",
	},
	{
		name:      "secret-fixture-leaks-into-output",
		file:      "internal/mcp/resource_registration.go",
		old:       `configJSON, err := json.MarshalIndent(s.config.PublicView(), "", "  ")`,
		new:       `configJSON, err := json.MarshalIndent(s.config, "", "  ")`,
		pkg:       "./internal/mcp",
		testRegex: "^TestSecretLeakRedactionAcrossRealPaths$",
	},
	{
		name: "clientip-stance-trusts-every-peer",
		file: "internal/clientip/clientip.go",
		old: `func (s Stance) Trusts(peer string) bool {
	ip := parseHost(peer)
	if ip == nil {
		return false
	}
	for _, n := range s.nets {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}`,
		new: `func (s Stance) Trusts(peer string) bool {
	_ = peer
	return true
}`,
		pkg:       "./internal/web",
		testRegex: "^TestRateLimitKeyIgnoresForgedForwardedHeaders$",
	},
	{
		// Spec 18 R18-12: the aggregate readiness decision must never be READY
		// while STARTING/DRAINING/STOPPED. A bypass that makes the aggregate
		// always ready must be killed by the lifecycle negative suite.
		name: "readiness-lifecycle-gate-removed",
		file: "internal/web/readiness.go",
		old: `func overall(checks []CheckState, lifecycle LifecycleState) (bool, string) {
	if lifecycle != LifecycleReady {
		return false, "not ready"
	}
	degraded := false`,
		new: `func overall(checks []CheckState, lifecycle LifecycleState) (bool, string) {
	_ = checks
	_ = lifecycle
	return true, "ready"
	degraded := false`,
		pkg:       "./internal/web",
		testRegex: "^TestLifecycleDrainingAndStoppedAreNonReady$",
	},
	{
		// Spec 18 R18-09/R18-13: a required check that cannot run must never be
		// converted to PASS. A bypass that turns a failing required probe into
		// PASS must be killed by the bounded-evidence negative suite.
		name: "readiness-required-probe-failure-swallowed",
		file: "internal/web/readiness.go",
		old: `	if err := run(ctx); err != nil {
		st.Result = ResultNotReady
		st.Reason = reason + "_failed"
		return st
	}`,
		new: `	_ = run(ctx)
	st.Result = ResultPass
	st.Reason = reason + "_ok"
	return st`,
		pkg:       "./internal/web",
		testRegex: "^TestLivenessIsLocalAndReadinessGatesTraffic$",
	},
	{
		// Spec 12 Sec. 3.3.4: a CORS preflight must be answered for a declared
		// route only. A bypass that lets every OPTIONS request through (so the
		// catch-all fallback declares an undeclared path) must be killed by the
		// declared-preflight negative suite.
		name: "preflight-declared-route-guard-removed",
		file: "internal/web/preflight.go",
		old: `			if pattern := c.Path(); pattern != "" && strings.Contains(pattern, "*") {
				return echo.NewHTTPError(http.StatusNotFound, "no such route")
			}`,
		new:       `			_ = strings.Contains`,
		pkg:       "./internal/web",
		testRegex: "^TestPreflightDeclaredRouteOnly$",
	},
	{
		// Spec 12 Sec. 3.3.2: production wildcard/empty CORS origins are a hard
		// error, never a substitution. A bypass that substitutes the dev
		// defaults instead of failing must be killed by the effective-origins
		// negative suite.
		name: "cors-production-wildcard-substituted-not-refused",
		file: "internal/config/cors.go",
		old: `	if len(c.CORSAllowedOrigins) == 0 {
		if c.ProductionMode {
			return nil, false, fmt.Errorf("CORS_ALLOWED_ORIGINS must not be empty in production")
		}
		return append([]string(nil), defaultDevCORSOrigins...), true, nil
	}`,
		new: `	if len(c.CORSAllowedOrigins) == 0 {
		return append([]string(nil), defaultDevCORSOrigins...), true, nil
	}`,
		pkg:       "./internal/config",
		testRegex: "^TestEffectiveCORSOrigins$",
	},
	{
		// Spec 12 Sec. 3.1: the declared exposure registry is the single skip
		// source and a route not declared public is authenticated (deny by
		// default). A bypass that makes every request public must be killed by
		// the deny-by-default negative suite.
		name: "exposure-registry-always-public",
		file: "internal/web/exposure.go",
		old: `func ExposureFor(method, pattern, requestPath string) ExposureClass {
	if rule, ok := lookupRule(method, pattern, requestPath); ok {
		return rule.class
	}
	return ExposureAuthenticated
}`,
		new: `func ExposureFor(method, pattern, requestPath string) ExposureClass {
	_, _, _ = method, pattern, requestPath
	return ExposurePublic
}`,
		pkg:       "./internal/web",
		testRegex: "^TestExposureRegistryDeniesByDefault$",
	},
	{
		// Spec 12 Sec. 3.6 / Spec 17 R17-03: HSTS is emitted only for a verified
		// public HTTPS origin. A bypass that emits it unconditionally asserts a
		// security posture the operator never declared and must be killed by the
		// HSTS negative suite.
		name: "hsts-emitted-for-non-public-origin",
		file: "internal/config/headers.go",
		old: `	if !c.TLSEnabled {
		return false
	}
	profile, err := NormalizeDeploymentProfile(c.DeploymentProfile)
	if err != nil {
		return false
	}
	return profile == DeploymentProfilePublic`,
		new:       `	return true`,
		pkg:       "./internal/web",
		testRegex: "^TestSecurityHeaders_HSTSOnlyOnVerifiedPublicTLS$",
	},
	{
		// Spec 12 Sec. 3.1 rule 3: the static-asset rule is method- and
		// prefix-constrained. A bypass that drops the /api/ exclusion (the old
		// unbounded suffix exemption) must be killed by the asset-rule negative
		// suite.
		name: "exposure-asset-rule-api-exclusion-removed",
		file: "internal/web/exposure.go",
		old: `	if r.assetSuffix {
		if strings.HasPrefix(requestPath, "/api/") {
			return false
		}`,
		new: `	if r.assetSuffix {
		if false {
			return false
		}`,
		pkg:       "./internal/web",
		testRegex: "^TestExposureRegistryAssetRuleStaysConstrained$",
	},
	{
		// Spec 16 R16-01/R16-04: a resource read must be authorized by the same
		// principal decision model as a tool call. A bypass that makes the
		// resource boundary always permit must be killed by the resource-read
		// negative suite.
		name: "resource-read-authz-always-permits",
		file: "internal/mcp/resource_policy.go",
		old: `	decision := auth.Decide(caller, action)
	// Record the decision with the same audit shape as a tool call. A resource
	// read is not a security-sensitive mutation, so a missing durable audit is
	// not fatal here (required=false).
	_ = s.mcpAuditDecision(ctx, caller, action, decision, false)
	if !decision.Allow {
		return errResourcePermissionDenied
	}
	return nil`,
		new: `	_ = action
	_ = caller
	return nil`,
		pkg:       "./internal/mcp",
		testRegex: "^TestStreamableHTTPResourceReadAuthorization$",
	},
	{
		// Spec 11 Sec. 4.5.2 / acceptance criterion 8: once the configured
		// legacy-acceptance deadline has passed, a legacy shared key must be
		// refused. A bypass that neuters the removal switch (so a legacy key is
		// accepted forever) must be killed by the legacy-acceptance suite.
		name:      "legacy-acceptance-removal-switch-ignored",
		file:      "internal/web/middleware.go",
		old:       `if legacyConfigured && time.Now().After(legacyDeadline) {`,
		new:       `if legacyConfigured && false && time.Now().After(legacyDeadline) {`,
		pkg:       "./internal/web",
		testRegex: "^TestAPIKeyAuth_LegacyAcceptanceRemovalSwitch$",
	},
	{
		// Spec 16 Sec. 4 / R16-09: a revocation visible in the registry source must
		// propagate to denial within the published bound. A bypass that makes the
		// in-place reload a no-op (so a revoked credential is never re-evaluated)
		// must be killed by the shared-registry revocation suite.
		name:      "registry-reload-once-noop-revocation-never-propagates",
		file:      "internal/auth/reloader.go",
		old:       `	return r.ReloadFromSources(s.InlineJSON, s.FilePath, key)`,
		new:       "\t_ = key\n\t_ = s\n\treturn nil",
		pkg:       "./internal/mcp",
		testRegex: "^TestSharedRegistryRevocationPropagatesInProcess$",
	},
	{
		// Spec 17 R17-04: outside the isolated local boundary, DB/Redis transit
		// must be authenticated and encrypted. A bypass that makes the storage
		// transit gate always pass (so a nonlocal plaintext posture starts) must
		// be killed by the storage-transit negative suite.
		name: "storage-transit-gate-always-permits",
		file: "internal/config/storage.go",
		old: `	if profile == DeploymentProfileLocal {
		return nil
	}
	if c.DBSSLMode != "verify-full" {`,
		new: `	_ = profile
	return nil
	if c.DBSSLMode != "verify-full" {`,
		pkg:       "./internal/config",
		testRegex: "^TestValidateCouplesStorageTransitToProfile$",
	},
	{
		// Spec 17 R17-05: outside the local boundary, a production/nonlocal
		// deployment must reject known placeholder/default credentials. A bypass
		// that makes the default-credential gate always permit (so the shipped
		// Compose fallback starts a public deployment) must be killed by the
		// default-credential negative suite.
		name: "default-credential-gate-always-permits",
		file: "internal/config/credentials.go",
		old: `func IsPlaceholderCredential(value string) bool {
	v := strings.ToLower(strings.TrimSpace(value))
	if v == "" {
		return true
	}`,
		new: `func IsPlaceholderCredential(value string) bool {
	_ = value
	return false
	v := strings.ToLower(strings.TrimSpace(value))
	if v == "" {
		return true
	}`,
		pkg:       "./internal/config",
		testRegex: "^TestValidateCouplesDefaultCredentialGateToProfile$",
	},
	{
		// Spec 17 R17-06: a secret may be supplied from a read-only mounted file
		// instead of the environment, and a missing/permissive/empty file must
		// stop startup. A bypass that silently accepts an unset secret (so the
		// process starts with no credential at all) must be killed by the
		// secret-source negative suite.
		name: "secret-source-requirement-always-satisfied",
		file: "internal/config/secret_sources.go",
		old: `	for _, s := range c.secretSources() {
		if strings.TrimSpace(*s.value) != "" {
			continue
		}
		if s.optional {
			// Not required at the load boundary; a deployment that needs it
			// (nonlocal/production) is gated by its own R17-06 check.
			continue
		}
		if strings.TrimSpace(*s.file) != "" {`,
		new: `	for _, s := range c.secretSources() {
		_ = s
		continue
		if strings.TrimSpace(*s.value) != "" {
			continue
		}
		if s.optional {
			// Not required at the load boundary; a deployment that needs it
			// (nonlocal/production) is gated by its own R17-06 check.
			continue
		}
		if strings.TrimSpace(*s.file) != "" {`,
		pkg:       "./internal/config",
		testRegex: "^TestValidateRequiresASecretSource$",
	},
	{
		// Spec 17 R17-08: credential material must never reach logs. The request
		// logger wrote the raw RequestURI, so a query-string credential
		// (?token=…, ?api_key=…) landed in the log in cleartext. A bypass that
		// makes the redactor a no-op (logging the raw URI again) must be killed
		// by the request-log redaction suite.
		name: "request-uri-query-redaction-removed",
		file: "internal/middleware/redact.go",
		old: `	if i := strings.IndexByte(rawURI, '?'); i >= 0 {
		return rawURI[:i] + redactedQuery
	}
	return rawURI`,
		new: `	_ = strings.IndexByte(rawURI, '?')
	_ = redactedQuery
	return rawURI`,
		pkg:       "./internal/middleware",
		testRegex: "^TestRequestLoggerWithholdsQueryString$",
	},
	{
		// Spec 17 R17-09: when the debug/pprof endpoint is enabled it must be
		// loopback-only and time-boxed, and the gate must run inside Validate.
		// A bypass that makes the debug-posture gate always permit (so a
		// non-loopback, unbounded administrative surface starts) must be killed
		// by the debug-posture negative suite.
		name: "debug-endpoint-posture-gate-always-permits",
		file: "internal/config/debug.go",
		old: `func (c *Config) ValidateDebugEndpoint() error {
	if c == nil || !c.PProfEnabled {
		return nil
	}`,
		new: `func (c *Config) ValidateDebugEndpoint() error {
	_ = c
	return nil
	if c == nil || !c.PProfEnabled {
		return nil
	}`,
		pkg:       "./internal/config",
		testRegex: "^TestValidateCouplesDebugPostureToStartup$",
	},
	{
		// Spec 17 R17-07: the registry verifier key must carry real entropy —
		// "a length check is not an entropy proof". A bypass that neuters the
		// entropy floor (so a zero-entropy key such as strings.Repeat("x", 64)
		// is accepted as the HMAC key behind every stored verifier) must be
		// killed by the verifier-key strength suite.
		name: "verifier-key-entropy-floor-removed",
		file: "internal/auth/registry.go",
		old: `		if err := keymaterial.ValidateVerifierKeyEntropy(string(k.key), keymaterial.MinVerifierKeyBits); err != nil {
			return nil, err
		}`,
		new:       `		_ = keymaterial.ValidateVerifierKeyEntropy(string(k.key), keymaterial.MinVerifierKeyBits)`,
		pkg:       "./internal/auth",
		testRegex: "^TestNewRejectsZeroEntropyVerifierKey$",
	},
	{
		// Spec 17 R17-02: before starting a nonlocal listener the process must
		// fail closed on an unproven ingress posture (public without proven TLS
		// termination and direct-backend denial; tailnet without verified private
		// ingress and encrypted authenticated transport). A bypass that makes the
		// ingress gate always permit (so a public/tailnet deployment starts on an
		// unproven or plaintext exposure) must be killed by the ingress-posture
		// negative suite.
		name: "ingress-posture-gate-always-permits",
		file: "internal/config/ingress.go",
		old: `	if profile == DeploymentProfileLocal {
		return nil
	}

	path := strings.TrimSpace(c.DeploymentPreflightFile)`,
		new: `	if profile == DeploymentProfileLocal {
		return nil
	}
	_ = profile
	return nil

	path := strings.TrimSpace(c.DeploymentPreflightFile)`,
		pkg:       "./internal/config",
		testRegex: "^TestValidateCouplesIngressPostureToStartup$",
	},
	{
		// Spec 17 R17-08: credential material must never reach logs or error
		// surfaces. The webhook delivery-failure log wrote the raw target URL and
		// the transport error (a *url.Error embedding the FULL URL), so a
		// query-string credential (?token=***, ?api_key=***, a signed URL) landed
		// in the log, the stored delivery row and the get_webhook_deliveries
		// tool response. A bypass that makes the URL redactor a no-op must be
		// killed by the delivery-log redaction suite.
		name: "webhook-target-url-query-redaction-removed",
		file: "internal/notifications/redact.go",
		old: `func RedactURLsInText(text string) string {
	if text == "" {
		return ""
	}`,
		new: `func RedactURLsInText(text string) string {
	return text
	if text == "" {
		return ""
	}`,
		pkg:       "./internal/notifications",
		testRegex: "^TestWebhookDeliveryFailureLogWithholdsTargetQuery$",
	},
	{
		// Spec 16 R16-08: a security-sensitive MCP mutation must fail closed when
		// its required durable audit record cannot be written. A bypass that
		// stops requiring the durable record (so an admin mutation proceeds with
		// no attributable evidence) must be killed by the MCP audit-durability
		// negative suite over the real StreamableHTTP endpoint.
		name: "mcp-required-audit-gate-removed",
		file: "internal/mcp/server.go",
		old: `	required := auth.IsSensitiveMCPTool(name) || action.Kind == auth.ActionAdmin
	if err := s.mcpAuditDecision(ctx, caller, action, decision, required); err != nil {`,
		new: `	required := false
	if err := s.mcpAuditDecision(ctx, caller, action, decision, required); err != nil {`,
		pkg:       "./internal/mcp",
		testRegex: "^TestMCPAuditDurabilityFailsClosed$",
	},
	{
		// Spec 16 R16-09 (operator audit) / Spec 17 R17-10 (log opaque rotation
		// events): an applied credential-registry replacement or verifier-key
		// rotation must leave an attributable audit event. A bypass that stops
		// notifying the observer (so rotations happen silently) must be killed by
		// the rotation-audit negative suite.
		name:      "credential-rotation-audit-never-emitted",
		file:      "internal/auth/rotation_audit.go",
		old:       "\tif observer != nil {",
		new:       "\tif observer != nil && false {",
		pkg:       "./internal/auth",
		testRegex: "^TestRotationAuditReloadEmitsOpaqueEvent$",
	},
	{
		// Spec 19 R19-09 (static assets and path/method bypasses): the Web UI
		// shell route is declared public, so a request path must never escape
		// the web root. The pre-fix handler concatenated the raw request path
		// onto the root and called c.File, so an unauthenticated
		// `/web/../<file>` served any readable file. A bypass that restores that
		// concatenation must be killed by the SPA confinement negative suite.
		name: "spa-shell-path-traversal-reopened",
		file: "internal/web/spa.go",
		old: `		name := strings.TrimPrefix(path.Clean("/"+rel), "/")
		if name == "" || name == "." {
			name = "index.html"
		}
		if !fs.ValidPath(name) {
			return echo.ErrNotFound
		}

		sub := os.DirFS(root)
		if fi, err := fs.Stat(sub, name); err == nil && !fi.IsDir() {
			return echo.StaticFileHandler(name, sub)(c)
		}
		return echo.StaticFileHandler("index.html", sub)(c)`,
		new: `		// MUTATION: pre-fix vulnerable concatenation (compiles; leaks).
		_ = path.Clean
		_ = fs.ValidPath
		_ = strings.TrimPrefix
		filePath := root + rel
		if _, err := os.Stat(filePath); err == nil {
			return c.File(filePath)
		}
		return c.File(root + "/index.html")`,
		pkg:       "./internal/web",
		testRegex: "^TestSPAHandlerRefusesPathTraversal$",
	},
	{
		name: "webhook-rotation-overlap-key-dropped",
		file: "internal/notifications/webhook_rotation.go",
		old: `	if wh.SecretHMACPrevious == "" || wh.SecretHMACRotatedAt == nil {
		return keys
	}
	if !now.Before(wh.SecretHMACRotatedAt.Add(WebhookRotationOverlap)) {
		// The overlap has elapsed: the outgoing key is invalid. The record is
		// left in place (a caller may still cut it over explicitly) but it is
		// not offered for signing.
		return keys
	}
	keys = append(keys, WebhookSigningKey{
		KeyID:  WebhookKeyFingerprint(wh.SecretHMACPrevious),
		Secret: wh.SecretHMACPrevious,
	})
	return keys`,
		new: `	// MUTATION: the outgoing key is never offered, so a staged rotation
	// silently drops the overlap and a not-yet-cut-over receiver cannot verify.
	_ = now
	return keys`,
		pkg:       "./internal/notifications",
		testRegex: "^TestWebhookRotationOverlapOffersBothKeys$",
	},
	{
		// Spec 17 R17-06: webhook signing material must be encrypted at rest. A
		// bypass that makes the at-rest reader pass a sealed value through as if
		// it were plaintext (fail-open) must be killed by the negative suite
		// that requires a sealed value to be refused when no key is configured.
		name: "webhook-secret-atrest-fail-open",
		file: "internal/database/webhooks.go",
		old: `	if s == nil || s.sealer == nil {
		if secretbox.IsSealed(stored) {
			return "", errors.New("webhook signing material is encrypted at rest but no WEBHOOK_ENCRYPTION_KEY is configured")
		}
		return stored, nil
	}`,
		new: `	if s == nil || s.sealer == nil {
		// MUTATION: pass a sealed value through as if it were the plaintext key.
		return stored, nil
	}`,
		pkg:       "./internal/database",
		testRegex: "^TestWebhookScanRefusesSealedValueWithoutKey$",
	},
	{
		// Spec 17 R17-06: a provider secret (FALLBACK_API_KEY / OPENAI_API_KEY)
		// may be supplied from a read-only mounted file. A bypass that skips
		// resolving a configured provider-key file (so the secret silently stays
		// unset) must be killed by the provider-key negative suite.
		name: "provider-secret-file-source-ignored",
		file: "internal/config/secret_sources.go",
		old: `	for _, s := range c.secretSources() {
		filePath := strings.TrimSpace(*s.file)
		if filePath == "" {
			continue
		}
		if strings.TrimSpace(*s.value) != "" {
			// Inline material present: it wins and the file is not read.
			continue
		}`,
		new: `	for _, s := range c.secretSources() {
		filePath := strings.TrimSpace(*s.file)
		if filePath == "" {
			continue
		}
		if strings.Contains(s.name, "API_KEY") {
			// MUTATION: skip provider-key files, leaving the secret unset.
			continue
		}
		if strings.TrimSpace(*s.value) != "" {
			// Inline material present: it wins and the file is not read.
			continue
		}`,
		pkg:       "./internal/config",
		testRegex: "^TestProviderKeysAcceptFileSources$",
	},
	{
		// Spec 19 R19-09: the declared static-asset rule must never exempt an
		// /api/ path. Reintroducing the unbounded suffix bypass (dropping the
		// /api/ exclusion) is the historical defect this row exists to catch;
		// the R19-09 named-coverage suite must kill it.
		name: "exposure-asset-rule-api-exclusion-removed",
		file: "internal/web/exposure.go",
		old: `	if r.assetSuffix {
		if strings.HasPrefix(requestPath, "/api/") {
			return false
		}
		if method != http.MethodGet && method != http.MethodHead {
			return false
		}`,
		new: `	if r.assetSuffix {
		if method != http.MethodGet && method != http.MethodHead {
			return false
		}`,
		pkg:       "./internal/web",
		testRegex: "^TestR1909AssetShapedAPIPathsDenyThroughRealChain$",
	},
	{
		// Spec 16 Sec. 4 R16-09 / Spec 17 R17-10: a registered credential must
		// expire within 90 days. Dropping the validity bound (so a record with
		// no expiry, or an over-long window, is accepted) reintroduces the
		// unbounded-grant defect this row exists to catch; the registry
		// validity suite must kill it.
		name: "credential-validity-bound-removed",
		file: "internal/auth/registry.go",
		old: `		if r.ExpiresAt.IsZero() {
			return nil, fmt.Errorf("credential registry record %d: missing expires_at (Spec 16 Sec. 4 / R17-10: new credentials expire within %d days)", i, int(MaxCredentialValidity.Hours()/24))
		}
		reference := now
		if !r.IssuedAt.IsZero() {
			reference = r.IssuedAt
		}
		if r.ExpiresAt.Sub(reference) > MaxCredentialValidity {
			return nil, fmt.Errorf("credential registry record %d: validity window exceeds the %d-day maximum (Spec 16 Sec. 4 / R17-10)", i, int(MaxCredentialValidity.Hours()/24))
		}`,
		new:       `		// MUTATION: credential validity bound removed.`,
		pkg:       "./internal/auth",
		testRegex: "^TestRegistryRequiresExpiry$",
	},
	{
		// Spec 01: the injection tools were registered, dispatched and
		// advertised while absent from the authorization action table, so the
		// deny-by-default classifier refused every call. Dropping the two
		// entries reintroduces that defect; the registry/action-table agreement
		// suite must kill it.
		name: "injection-tools-unclassified-in-action-table",
		file: "internal/auth/authz.go",
		old: `
	// Spec 01 injection tools are read-class: they analyse text and return a
	// verdict with no side effect, like their content-tool siblings above.
	// Classifying them is what makes them callable at all — an unclassified
	// tool is denied by ClassifyMCPTool before any handler runs.
	"guardrail_detect_injection":   ActionRead,
	"guardrail_scan_text_batch":    ActionRead,`,
		new:       ``,
		pkg:       "./internal/mcp",
		testRegex: "^TestEveryRegisteredToolHasActionClass$",
	},
	{
		// Spec 08 R08-4.2.5: a status report must not claim an unexercised
		// component is active protection. The mutation makes `active` true for
		// every component regardless of measured state — the exact
		// overstatement the requirement forbids.
		name:      "controlplane-active-claim-ignores-state",
		file:      "internal/controlplane/evaluate.go",
		old:       "cs.Active = cs.State == StateExercised",
		new:       "cs.Active = true // mutation: claim activity regardless of state",
		pkg:       "./internal/controlplane",
		testRegex: "^TestInstalledIsNotReachableIsNotExercised$",
	},
	{
		// Spec 08 R08-4.2.4: readiness must not treat presence as availability.
		// The mutation counts an `installed`/`initialized` mandatory component
		// as available, so an instance whose control is unreachable reports
		// ready — the exact defect the requirement exists to prevent.
		name:      "controlplane-readiness-presence-as-availability",
		file:      "internal/controlplane/readiness.go",
		old:       "\t\t\tmr.Available = false\n\t\t\tmr.Exercised = false\n\t\t\tmr.Reason = \"not_reachable_\" + string(cs.State)",
		new:       "\t\t\tmr.Available = true // mutation: presence counted as availability",
		pkg:       "./internal/controlplane",
		testRegex: "^TestReadinessMandatoryInstalledIsNotAvailable$",
	},
	{
		// Spec 08 R08-4.4.4 / acceptance criterion 8: rollback restores the prior
		// manifest and policy digest AS A UNIT. The mutation trusts the recorded
		// digest instead of recomputing the content it just restored, which is
		// exactly what a manifest mutated in place survives — "restored the
		// object we recorded" reported as success over a changed composition.
		name: "controlplane-rollback-trusts-recorded-digest",
		file: "internal/controlplane/governance.go",
		old: `	if got := g.prior.manifest.Digest(); got != g.prior.digest {
		return fail("prior composition digest changed before restore: recorded %s, recomputed %s",
			g.prior.digest, got)
	}`,
		new:       "	_ = g.prior.digest // mutation: trust the recorded digest",
		pkg:       "./internal/controlplane",
		testRegex: "^TestRollbackDetectsInPlaceMutationOfThePriorUnit$",
	},
	{
		// Spec 16 Sec. 4 R16-09: issuance must not author a registry the server
		// would reject. WriteRegistryFile validates the WHOLE set through the
		// same buildSnapshot the loader runs, so an append can never replace a
		// live registry with something unloadable. The mutation drops that
		// validation and writes whatever it was handed.
		name:      "credential-issuance-writes-unvalidated-registry",
		file:      "internal/auth/issuance.go",
		old:       "\tif _, err := New(verifierKey, records); err != nil {\n\t\treturn err\n\t}\n\n\tbody, err := json.MarshalIndent(records, \"\", \"  \")",
		new:       "\tbody, err := json.MarshalIndent(records, \"\", \"  \")",
		pkg:       "./internal/auth",
		testRegex: "^TestWriteRegistryFileRefusesInvalidSet$",
	},
	{
		// Spec 08 R08-4.3.6: a retained record must be verified before it is
		// returned. The mutation drops the detached-signature check, so an
		// edited bundle reads back as evidence.
		name:      "controlplane-retained-evidence-signature-not-verified",
		file:      "internal/controlplane/evidencestore.go",
		old:       "\tif err := evidence.VerifyDetached(s.publicKey(), rec.Purpose, payload, rec.Signature); err != nil {\n\t\treturn nil, fmt.Errorf(\"evidence record %q is unverified: %w\", recordDigest, err)\n\t}",
		new:       "\t_ = payload // mutation: skip signature verification",
		pkg:       "./internal/controlplane",
		testRegex: "^TestEvidenceStoreRefusesATamperedRecord$",
	},
	{
		// Spec 08 R08-4.3.6: retention must actually delete past the window.
		// The mutation makes the sweep stop before removing anything, so the
		// store grows without bound while reporting a configured window.
		name:      "controlplane-evidence-retention-never-sweeps",
		file:      "internal/controlplane/evidencestore.go",
		old:       "\t\tif age <= s.cfg.Retention {\n\t\t\tbreak\n\t\t}",
		new:       "\t\tif true { // mutation: retention never fires\n\t\t\tbreak\n\t\t}",
		pkg:       "./internal/controlplane",
		testRegex: "^TestEvidenceStoreSweepDeletesPastRetentionAndAudits$",
	},
	{
		// Spec 08 R08-4.3.3: evidence must not carry secret values. The
		// mutation removes redaction entirely, leaving only the length bound.
		name:      "controlplane-evidence-redaction-disabled",
		file:      "internal/controlplane/redact.go",
		old:       "func RedactDetail(detail string) string {",
		new:       "func RedactDetail(detail string) string {\n\treturn BoundDetail(detail) // mutation: no redaction",
		pkg:       "./internal/controlplane",
		testRegex: "^TestBundleCarriesNoCredentialMaterial$",
	},
	{
		// Spec 08 R08-4.1.5: a profile must state required checks and minimum
		// evidence, not merely a list of installed components. The mutation
		// restores the pre-change behaviour — an empty requirement set resolves
		// cleanly — so a manifest that constrains nothing loads and evaluates.
		name:      "controlplane-requirement-set-may-be-empty",
		file:      "internal/controlplane/manifest.go",
		old:       "\t\treturn errors.New(\"manifest declares no profile requirements; a profile must state required checks and minimum evidence (R08-4.1.5)\")",
		new:       "\t\treturn nil // mutation: a profile with no obligations resolves",
		pkg:       "./internal/controlplane",
		testRegex: "^TestManifestWithoutRequirementsIsRefused$",
	},
	{
		// Spec 08 R08-4.1.5: an unmet requirement must prevent `pass`. The
		// mutation marks every requirement met, so a composition that failed its
		// own declared floor still reports success.
		name:      "controlplane-requirement-always-met",
		file:      "internal/controlplane/evaluate.go",
		old:       "\t\tres.Met = len(res.Unmet) == 0",
		new:       "\t\tres.Met = true // mutation: a requirement is met whatever it measured",
		pkg:       "./internal/controlplane",
		testRegex: "^TestUnmetRequirementPreventsPass$",
	},
	{
		// Spec 07 R07-4.2.1: a higher-tier pack must not be able to lower a
		// mandatory core rule without a reviewed exception. The mutation stops
		// the resolver from noticing a weakening at all, so every override
		// reads as a legitimate strengthening and a control can be shed with no
		// record — the state this requirement exists to end.
		name:      "policy-precedence-weakening-undetected",
		file:      "internal/guardrails/policy_precedence.go",
		old:       "\t\tif hasLowerTier {\n\t\t\tapp.Weakened = enforcementRank[top.rule.Enforcement] < enforcementRank[base.Enforcement] || top.rule.Tool != base.Tool\n\t\t}",
		new:       "\t\tif hasLowerTier {\n\t\t\tapp.Weakened = false // mutation: an override always reads as a strengthening\n\t\t}",
		pkg:       "./internal/guardrails",
		testRegex: "^TestPrecedence_LowerTierCannotWeakenCoreWithoutAnException$",
	},
	{
		// Spec 08 R08-4.5.4: a process running a policy set it did not declare
		// is broken, not merely unmeasured. The mutation drops the failure, so a
		// provenance mismatch is reported and then ignored by the verdict — the
		// exact shape where evidence names a defect that nothing acts on.
		name:      "controlplane-provenance-mismatch-does-not-fail",
		file:      "internal/controlplane/evaluate.go",
		old:       "\tif b.Provenance == ProvenanceMismatch {\n\t\tfailed = true",
		new:       "\tif b.Provenance == ProvenanceMismatch {\n\t\t_ = failed // mutation: an undeclared policy set is only reported",
		pkg:       "./internal/controlplane",
		testRegex: "^TestProvenanceMismatchIsFailedNotIncomplete$",
	},
	{
		// Spec 07 R07-4.3.4 — with a trusted key set configured, an unsigned
		// pack MUST block resolution. The mutation makes verification quietly
		// optional: the pack is reported `pinned` and resolution succeeds. That
		// is the failure mode this requirement exists for — an enabled control
		// that silently does nothing looks exactly like a deployment with no
		// signed packs.
		name: "policy-pack-unsigned-allowed-when-verification-enabled",
		file: "internal/guardrails/policy_signature.go",
		old: "\t\ttrust.State = TrustLocallyModified\n" +
			"\t\treturn trust, fmt.Errorf(\"policy pack %q has no signature but signature verification is enabled (R07-4.3.4); state=%s\",\n" +
			"\t\t\trel, TrustLocallyModified)",
		new: "\t\ttrust.State = TrustPinned\n" +
			"\t\t_ = rel // mutation: verification enabled but an unsigned pack is accepted",
		pkg:       "./internal/guardrails",
		testRegex: "^TestVerificationEnabledRefusesUnsignedPack$",
	},
	{
		// Spec 06: a probe must observe the control the requirement NAMES,
		// not a control that merely happens to be configured. The mutation
		// restores the alias that made EU AI Act Art. 50 report an OBSERVED
		// ACTIVE control the moment a content-filter backend was attached,
		// while no watermarking exists in the tree at all — a declared,
		// acknowledged gap turned into a measured compliance claim on the path
		// built to stop restating declarations.
		name: "compliance-watermark-probe-borrows-content-filter-status",
		file: "internal/guardrails/engine_probes.go",
		old: "\t\t\"content_filter_privacy\": e.probeContentFilter,\n" +
			"\t\t\"provenance_tracking\":    e.probeProvenanceTracking,",
		new: "\t\t\"content_filter_privacy\":   e.probeContentFilter,\n" +
			"\t\t\"content_filter_watermark\": e.probeContentFilter, // mutation: watermarking borrows the filter's status\n" +
			"\t\t\"provenance_tracking\":      e.probeProvenanceTracking,",
		pkg:       "./internal/guardrails",
		testRegex: "^TestEngineProbes_ContentFilterStatusIsNotWatermarkingEvidence$",
	},
	{
		// Spec 06: an unmeasured control cannot contradict a declaration of
		// DEFICIENCY. The mutation drops the UNKNOWN branch, so "we did not
		// look" is judged by rank like any other state and a requirement the
		// database already marks "gap" is reported as an over-declaration — a
		// false finding in the opposite direction, from the same table.
		name: "compliance-unmeasured-judged-as-ordinary-disagreement",
		file: "internal/guardrails/compliance_probe.go",
		old: "\tif measured == FeatureUnknown {\n" +
			"\t\treturn declarationRank(declared) < declarationFull\n" +
			"\t}",
		new:       "\tif measured == FeatureUnknown {\n\t\t_ = declarationFull // mutation: unmeasured is ranked like any other state\n\t}",
		pkg:       "./internal/guardrails",
		testRegex: "^TestAssessRequirement_UnmeasuredDoesNotContradictADeclaredGap$",
	},
	{
		// Spec 01 Sec. 2.2: an enabled L1 matcher with ZERO compiled patterns is
		// constructible, and a matcher that can never fire reports Safe for text
		// it never evaluated. The mutation removes the zero-pattern guard so the
		// vacuous layer is built again.
		name: "injection-l1-enabled-with-zero-patterns-allowed",
		file: "internal/guardrails/injection_detection_patterns.go",
		old: "\tif len(patterns) == 0 {\n" +
			"\t\treturn fmt.Errorf(\"L1 pattern matching is enabled with zero compiled patterns; a matcher that can never fire reports Safe for text it never evaluated (Spec 01 Sec. 2.2)\")\n" +
			"\t}",
		new:       "\t_ = patterns // mutation: an enabled matcher with no compiled pattern is accepted",
		pkg:       "./internal/guardrails",
		testRegex: "^TestEnabledL1WithZeroPatternsIsRefused$",
	},
	{
		// Spec 01 Sec. 4.2: a blocklist the operator DECLARED but that cannot be
		// read used to be logged and skipped, so the layer enforced less than the
		// review trail claimed while every scan still returned a verdict. The
		// mutation restores the warn-and-continue behaviour.
		name: "injection-declared-blocklist-unreadable-is-skipped",
		file: "internal/guardrails/injection_detection_patterns.go",
		old: "\t\tif err != nil {\n" +
			"\t\t\treturn fmt.Errorf(\"declared blocklist %q could not be read (Spec 01 Sec. 4.2): %w\", path, err)\n" +
			"\t\t}",
		new:       "\t\tif err != nil {\n\t\t\tcontinue // mutation: a declared-but-unreadable blocklist is skipped\n\t\t}",
		pkg:       "./internal/guardrails",
		testRegex: "^TestDeclaredBlocklistThatCannotBeReadIsRefused$",
	},
	{
		// Spec 03 Sec. 4.x: every execution path piped the child's stdout and
		// stderr into an unbounded bytes.Buffer, so the declared memory limit
		// constrained the CONTAINER and not the server collecting its output.
		// The mutation restores an effectively unbounded collector by moving the
		// cap out of reach — the pre-fix behaviour, expressed as a compilable
		// edit rather than by re-introducing the removed import.
		name:      "sandbox-output-capture-unbounded",
		file:      "internal/guardrails/sandbox_output.go",
		old:       "\treturn &boundedCapture{limit: limit}",
		new:       "\treturn &boundedCapture{limit: 1 << 40} // mutation: the cap is out of reach",
		pkg:       "./internal/guardrails",
		testRegex: "^TestExecuteBoundsUnboundedOutput$",
	},
	{
		// Spec 03 Sec. 3.4 / Sec. 5.1: the L2 mount set was assembled in two
		// places. containerHardeningArgs always emitted `--tmpfs /tmp` and execL2
		// also emitted `-v /tmp:/tmp:rw` whenever the policy declared /tmp
		// writable — which the SHIPPED DEFAULTS do. Two mounts at one destination
		// make the runtime refuse the container (exit 125), which isSetupError
		// reads as a setup failure, so every default deployment silently ran one
		// isolation level lower than requested and reported success. The
		// mutation removes the guard that lets the bounded tmpfs satisfy a
		// declared scratch path, restoring the duplicate destination.
		name:      "sandbox-duplicate-mount-destination",
		file:      "internal/guardrails/sandbox_mounts.go",
		old:       "\t\tif isReservedScratch(abs) {",
		new:       "\t\tif false && isReservedScratch(abs) {",
		pkg:       "./internal/guardrails",
		testRegex: "^TestNoDestinationIsMountedTwice$",
	},
}

func findModuleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil && strings.Contains(string(data), "module "+modulePath) {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("could not locate module root (looking for module %s)", modulePath)
		}
		dir = parent
	}
}

// copyModule recursively copies src into dst.
func copyModule(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		// Never descend into VCS metadata.
		if d.IsDir() && d.Name() == ".git" {
			return fs.SkipDir
		}
		// A sibling test package may be writing/cleaning CWD-relative test
		// artifacts (e.g. internal/mcp tests create .teams/*.json in the source
		// tree) while this walk runs. WalkDir lists directory entries up front,
		// so such a file can vanish between readdir and open. Git-tracked files
		// never vanish mid-walk; skipping a gone transient entry is the correct
		// read of the tree.
		if !d.IsDir() && !d.Type().IsRegular() {
			return nil
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		in, err := os.Open(path)
		if err != nil {
			// A sibling test package may clean CWD-relative test artifacts
			// (e.g. internal/mcp tests remove .teams/*.json in the source
			// tree) between WalkDir's readdir and this open. Git-tracked
			// files never vanish mid-walk, so a gone transient entry is
			// correctly absent from the copy.
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		defer in.Close()
		out, err := os.Create(target)
		if err != nil {
			return err
		}
		defer out.Close()
		if _, err := io.Copy(out, in); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		t.Fatalf("copy module %s -> %s: %v", src, dst, err)
	}
}

// runGoTest runs `go test <pkg> -run <regex> -count=1` inside dir and returns
// the combined output and the command error (nil on PASS).
//
// The nested run is bounded by its own context: a child that hangs (a busy
// shared runner, a wedged build cache) must fail THIS test with a named
// timeout rather than consume the whole package budget and trip the outer
// `go test` panic with no cause named. The budget is generous because each
// case compiles the module fresh. WaitDelay bounds the tail after the context
// fires: CommandContext kills only the direct `go` process, and Wait otherwise
// blocks on the output pipes for as long as a surviving test binary holds them.
func runGoTest(dir, pkg, regex string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "test", pkg, "-run", regex, "-count=1")
	cmd.Dir = dir
	cmd.WaitDelay = 30 * time.Second
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return buf.String(), fmt.Errorf("nested go test %s -run %s exceeded its 8m budget (hung child, not a test failure)", pkg, regex)
	}
	return buf.String(), err
}

// TestNegativeSuitesKillInjectedBypass is the R19-04 mutation-kill control.
func TestNegativeSuitesKillInjectedBypass(t *testing.T) {
	if testing.Short() {
		t.Skip("mutation harness compiles the module; skipped under -short")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skipf("go toolchain not on PATH: %v", err)
	}
	root := findModuleRoot(t)

	for _, mc := range mutationCases {
		mc := mc
		t.Run(mc.name, func(t *testing.T) {
			modDir := filepath.Join(t.TempDir(), "mcp-server")
			copyModule(t, root, modDir)

			// Baseline: the real negative suite must PASS against protected
			// source, otherwise the kill result would be meaningless.
			out, err := runGoTest(modDir, mc.pkg, mc.testRegex)
			if err != nil {
				t.Fatalf("baseline suite must pass before mutation, got error %v:\n%s", err, out)
			}

			// Inject the bypass deterministically.
			path := filepath.Join(modDir, filepath.FromSlash(mc.file))
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read %s: %v", mc.file, err)
			}
			// Normalize CRLF so the mutation site matches regardless of the
			// checkout's autocrlf setting; Go is indifferent to line endings.
			src := strings.ReplaceAll(string(data), "\r\n", "\n")
			if n := strings.Count(src, mc.old); n != 1 {
				t.Fatalf("mutation site in %s matched %d times, want exactly 1", mc.file, n)
			}
			mutated := strings.Replace(src, mc.old, mc.new, 1)
			if err := os.WriteFile(path, []byte(mutated), 0o644); err != nil {
				t.Fatalf("write mutated %s: %v", mc.file, err)
			}

			// The same suite must now FAIL: the control is proven to detect the
			// bypass rather than passing regardless.
			out, err = runGoTest(modDir, mc.pkg, mc.testRegex)
			if err == nil {
				t.Fatalf("negative suite still PASSED against the injected bypass; mutation %q was not killed.\n%s", mc.name, out)
			}
			t.Logf("mutation %q killed: suite flipped PASS->FAIL\n%s", mc.name, firstLines(out, 12))
		})
	}
}

// firstLines trims captured output for readable logs.
func firstLines(s string, n int) string {
	lines := strings.Split(s, "\n")
	if len(lines) <= n {
		return s
	}
	return strings.Join(lines[:n], "\n") + fmt.Sprintf("\n... (%d more lines)", len(lines)-n)
}

// TestDocsGateCatchesBrokenInternalLink is the docs-gate half of R19-04
// (R19-11). The control is the real checked-in link checker
// (scripts/check-doc-links.sh), invoked here exactly as CI invokes it. A clean
// tree must pass; injecting a broken internal Markdown link must flip the same
// checker to FAIL.
//
// The script is fed on stdin with the scratch tree as the working directory so
// the check is portable across the Linux CI runner and a Windows host (WSL
// bash does not translate Windows-style path arguments).
func TestDocsGateCatchesBrokenInternalLink(t *testing.T) {
	if testing.Short() {
		t.Skip("docs-gate mutation harness spawns a shell; skipped under -short")
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("bash not on PATH; docs-gate checker cannot be exercised here: %v", err)
	}
	scriptPath := filepath.Join(filepath.Dir(findModuleRoot(t)), "scripts", "check-doc-links.sh")
	script, err := os.ReadFile(scriptPath)
	if err != nil {
		t.Fatalf("read docs-gate script %s: %v", scriptPath, err)
	}

	scratch := t.TempDir()
	writeDoc := func(name, body string) {
		if err := os.WriteFile(filepath.Join(scratch, name), []byte(body), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	writeDoc("a.md", "[good](./b.md)\n[external](https://example.com/x.md)\n")
	writeDoc("b.md", "target\n")

	// Baseline: a clean tree must pass, otherwise the kill result is vacuous.
	if out, err := runDocsGate(bash, scratch, script); err != nil {
		t.Fatalf("baseline docs gate must pass on a clean tree, got %v:\n%s", err, out)
	}

	// Inject the broken internal link (the bypass).
	writeDoc("a.md", "[broken](./missing.md)\n")

	out, err := runDocsGate(bash, scratch, script)
	if err == nil {
		t.Fatalf("docs gate PASSED against a broken internal link; mutation %q was not killed.\n%s",
			"broken-internal-doc-link", out)
	}
	t.Logf("docs-gate mutation killed: broken link flipped PASS->FAIL\n%s", firstLines(out, 8))
}

// runDocsGate runs the docs-gate link checker with dir as its working directory,
// passing the script body on stdin. A non-nil error means the gate reported a
// finding (or failed to run).
func runDocsGate(bash, dir string, script []byte) (string, error) {
	cmd := exec.Command(bash, "-s")
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(script)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	return buf.String(), err
}
