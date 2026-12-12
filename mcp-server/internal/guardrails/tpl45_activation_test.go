// spec: tpl-45-policy-pack-runtime
// TPL-45 — policy pack activation evidence: the manager-level candidate
// atomicity battery + the production-startup control matrix (the archived
// package's tasks 1.1-1.2 + the manager side of 2.2). Disposable pack/lock
// fixtures + ephemeral test signing keys (the package's fixture helpers);
// the production-signing keys are never used and no signature validity is
// labeled as policy approval.
package guardrails

import (
	"crypto/ed25519"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// tpl45Fixture builds the disposable fixture: pack + lock + the ephemeral
// signing key + the out-of-band trusted key set + the detached signature.
func tpl45Fixture(t *testing.T) (dir string, packRel string, trusted *TrustedKeySet, tools map[string]bool, priv ed25519.PrivateKey) {
	t.Helper()
	dir, _, packRel = signatureFixture(t)
	pub, priv := newSigningKey(t)
	raw, err := os.ReadFile(filepath.Join(dir, packRel))
	if err != nil {
		t.Fatalf("read fixture pack: %v", err)
	}
	writeSignature(t, dir, packRel, priv, raw)
	trustPath := writeTrustFile(t, dir, pub, 0o600, "")
	trusted = loadTrusted(t, trustPath)
	tools = knownToolsFor(t)
	return dir, packRel, trusted, tools, priv
}

// ---- 1.1/1.2 — the manager-level candidate atomicity ----

func TestTpl45_ValidCandidateActivatesAndRecordsTheDigest(t *testing.T) {
	dir, _, trusted, tools, _ := tpl45Fixture(t)

	mgr := NewPolicyPackManager()
	if err := mgr.ActivateFromVerified(dir, tools, trusted); err != nil {
		t.Fatalf("valid candidate must activate: %v", err)
	}
	set := mgr.Active()
	if set == nil {
		t.Fatal("the active set must be resolved after activation")
	}
	if digest := set.EffectiveDigest(); digest == "" {
		t.Fatal("the effective digest must be recorded")
	} else {
		t.Logf("tpl45: active effective digest=%s", digest)
	}
	if !set.Active() {
		t.Fatal("the resolved set must be active")
	}
	if rules := set.Rules(); len(rules) == 0 {
		t.Fatal("the pack must carry rules")
	}
	if packs := set.Packs(); len(packs) == 0 {
		t.Fatal("the resolved set must carry the pack record")
	}
}

// TestTpl45_ActivationBindsSignerDigestAndRuleAttribution is the in-process
// form of the production-startup evidence: the same ActivateFromVerified path
// main.go drives, with the out-of-band trust set loaded from disk. It asserts
// the three bindings the requirement names — the verified signer identity, the
// active effective digest, and the rule that governs a tool — and fails if any
// of them stops being recorded.
func TestTpl45_ActivationBindsSignerDigestAndRuleAttribution(t *testing.T) {
	dir, _, trusted, tools, _ := tpl45Fixture(t)

	mgr := NewPolicyPackManager()
	if err := mgr.ActivateFromVerified(dir, tools, trusted); err != nil {
		t.Fatalf("valid candidate must activate: %v", err)
	}
	set := mgr.Active()
	rows := set.TrustStates()
	if len(rows) != 1 {
		t.Fatalf("expected one trust row, got %d", len(rows))
	}
	if rows[0].State != TrustVerified {
		t.Fatalf("trust state = %q, want %q (signature validity is provenance, not approval)",
			rows[0].State, TrustVerified)
	}
	if !strings.HasPrefix(rows[0].KeyID, "ed25519:") {
		t.Fatalf("the verified signer key id is not recorded: %q", rows[0].KeyID)
	}

	digest := set.EffectiveDigest()
	if !strings.HasPrefix(digest, "sha256:") || len(digest) != len("sha256:")+64 {
		t.Fatalf("the active effective digest is not recorded: %q", digest)
	}

	ruleDigest, ruleID, ok := set.Attribution("guardrail_verify_file_read")
	if !ok || ruleID != "core.test.rule" {
		t.Fatalf("the rule governing the tool is not attributed: rule=%q ok=%v", ruleID, ok)
	}
	if ruleDigest != digest {
		t.Fatalf("the attribution digest %q is not the active effective digest %q", ruleDigest, digest)
	}
}

func TestTpl45_TamperedCandidateLeavesThePriorSetInForce(t *testing.T) {
	dir, packRel, trusted, tools, _ := tpl45Fixture(t)

	mgr := NewPolicyPackManager()
	if err := mgr.ActivateFromVerified(dir, tools, trusted); err != nil {
		t.Fatalf("valid candidate must activate: %v", err)
	}
	priorDigest := mgr.Active().EffectiveDigest()

	// The tampered candidate: flip a byte inside the pack body — the lock
	// digest and the signature no longer cover it.
	packPath := filepath.Join(dir, packRel)
	raw, err := os.ReadFile(packPath)
	if err != nil {
		t.Fatalf("read pack: %v", err)
	}
	tampered := append([]byte(nil), raw...)
	mid := len(tampered) / 2
	tampered[mid] ^= 0x01
	if err := os.WriteFile(packPath, tampered, 0o644); err != nil {
		t.Fatalf("write tampered pack: %v", err)
	}

	err = mgr.ActivateFromVerified(dir, tools, trusted)
	if err == nil {
		t.Fatal("the tampered candidate must not activate")
	}
	// The prior active set and digest remain unchanged (manager-level
	// behavior — the failed candidate never displaces the resolved set).
	if mgr.Active() == nil || mgr.Active().EffectiveDigest() != priorDigest {
		t.Fatalf("the prior set must remain in force (digest %s)", priorDigest)
	}
	t.Logf("tpl45: tampered candidate refused; prior digest %s in force", priorDigest)
}

// ---- 2.2 — the production-startup control matrix (manager side) ----

func TestTpl45_Control_UnusableTrustConfiguration(t *testing.T) {
	dir, _, _, _, _ := tpl45Fixture(t)
	bad := filepath.Join(dir, "missing-trust.json")
	if _, err := LoadTrustedKeySet(bad); err == nil {
		t.Fatal("an unreadable trust file must be an error (the unusable-trust control)")
	}
	t.Log("tpl45: unusable trust configuration refused at load")
}

func TestTpl45_Control_UnknownSigningKey(t *testing.T) {
	dir, packRel, trusted, tools, _ := tpl45Fixture(t)
	// Sign with a key the trusted set does not name (a fresh key pair; the
	// trust file still names the fixture's key).
	_, strangerPriv := newSigningKey(t)
	raw, err := os.ReadFile(filepath.Join(dir, packRel))
	if err != nil {
		t.Fatalf("read pack: %v", err)
	}
	body, err := SignPolicyPack(strangerPriv, raw)
	if err != nil {
		t.Fatalf("sign under the stranger key: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, packRel+".sig"), body, 0o644); err != nil {
		t.Fatalf("write stranger sig: %v", err)
	}
	mgr := NewPolicyPackManager()
	// The trusted set names the fixture's original key; the signature is the
	// stranger's — resolution must refuse (the signature does not verify
	// under the trusted key).
	if err := mgr.ActivateFromVerified(dir, tools, trusted); err == nil {
		t.Fatal("a pack signed under an unknown key must refuse resolution")
	} else {
		t.Logf("tpl45: unknown signing key refused: %v", err)
	}
}

func TestTpl45_Control_InvalidSignature(t *testing.T) {
	dir, packRel, trusted, tools, _ := tpl45Fixture(t)
	sigPath := filepath.Join(dir, packRel+".sig")
	sig, err := os.ReadFile(sigPath)
	if err != nil {
		t.Fatalf("read sig: %v", err)
	}
	corrupted := append([]byte(nil), sig...)
	corrupted[len(corrupted)/2] ^= 0x01
	if err := os.WriteFile(sigPath, corrupted, 0o644); err != nil {
		t.Fatalf("write corrupted sig: %v", err)
	}
	mgr := NewPolicyPackManager()
	if err := mgr.ActivateFromVerified(dir, tools, trusted); err == nil {
		t.Fatal("a corrupted signature must refuse activation")
	}
	t.Log("tpl45: invalid signature refused")
}

func TestTpl45_Control_ChangedPackBytesRefuseDrift(t *testing.T) {
	dir, packRel, trusted, tools, priv := tpl45Fixture(t)
	// Change the pack body and re-sign under the TRUSTED key — the signature
	// verifies but the lock's digest no longer matches (drift): the digest
	// control, distinct from the signature control.
	packPath := filepath.Join(dir, packRel)
	raw, err := os.ReadFile(packPath)
	if err != nil {
		t.Fatalf("read pack: %v", err)
	}
	changed := strings.Replace(string(raw), "test", "tast", 1)
	if changed == string(raw) {
		t.Skip("the fixture pack body carries no 'test' token to change")
	}
	if err := os.WriteFile(packPath, []byte(changed), 0o644); err != nil {
		t.Fatalf("write changed pack: %v", err)
	}
	body, err := SignPolicyPack(priv, []byte(changed))
	if err != nil {
		t.Fatalf("re-sign: %v", err)
	}
	if err := os.WriteFile(packPath+".sig", body, 0o644); err != nil {
		t.Fatalf("write re-signature: %v", err)
	}
	mgr := NewPolicyPackManager()
	err = mgr.ActivateFromVerified(dir, tools, trusted)
	if err == nil {
		t.Fatal("changed pack bytes must refuse (lock drift)")
	}
	t.Logf("tpl45: changed pack bytes refused: %v", err)
}

// ---- the server-drill fixture emitter ----

// TestTpl45_EmitServerDrillFixture materializes the disposable fixture
// (pack + lock + trusted-keys.json) under TPL45_FIXTURE_DIR for the
// isolated-server drill (task 2.1): the production configuration path with a
// valid locked/signed pack and the out-of-band ephemeral trust key. Skipped
// when the env var is unset.
func TestTpl45_EmitServerDrillFixture(t *testing.T) {
	out := os.Getenv("TPL45_FIXTURE_DIR")
	if out == "" {
		t.Skip("TPL45_FIXTURE_DIR unset")
	}
	dir, packRel, _, _, _ := tpl45Fixture(t)
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatalf("mkdir out: %v", err)
	}
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, rerr := filepath.Rel(dir, path)
		if rerr != nil {
			return rerr
		}
		dst := filepath.Join(out, rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		data, rerr := os.ReadFile(path)
		if rerr != nil {
			return rerr
		}
		// The trust file is a secret source (R17-06): mode 0600.
		mode := os.FileMode(0o644)
		if strings.HasSuffix(rel, "trusted-keys.json") {
			mode = 0o600
		}
		return os.WriteFile(dst, data, mode)
	})
	if err != nil {
		t.Fatalf("copy fixture: %v", err)
	}
	// Record the signer identity + the lock digest for the record.
	trustRaw, err := os.ReadFile(filepath.Join(out, "trusted-keys.json"))
	if err != nil {
		t.Fatalf("read trust file: %v", err)
	}
	lockRaw, err := os.ReadFile(filepath.Join(out, "LOCK.json"))
	if err != nil {
		t.Logf("tpl45: lock file name varies (pack rel %s); emitted tree:", packRel)
	}
	t.Logf("tpl45: fixture emitted to %s (pack %s; trust %d bytes; lock %d bytes)",
		out, packRel, len(trustRaw), len(lockRaw))
}
