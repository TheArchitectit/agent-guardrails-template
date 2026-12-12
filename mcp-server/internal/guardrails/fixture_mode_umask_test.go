//go:build !windows

// spec: TEST-FIXTURE-PERMISSIONS-01
package guardrails

// The control for TEST-FIXTURE-PERMISSIONS-01: a permission-sensitive fixture
// keeps its intended mode under a restrictive umask, so the rejection path it
// exists for is actually exercised.
//
// The cases set the REAL process umask (child-process state, restored with
// defer) around the REAL fixture writer, and then drive the REAL production
// reader (secretfile.Read) over the fixture. Under umask 0077 the old code
// produced 0600 and the group-readable rejection never ran; that is the
// regression this control exists to catch.

import (
	"fmt"
	"os"
	"strings"
	"syscall"
	"testing"

	"github.com/thearchitectit/guardrail-mcp/internal/secretfile"
)

func TestFixtureModeIsIndependentOfUmask(t *testing.T) {
	pub, _ := newSigningKey(t)

	for _, umask := range []int{0o077, 0o022} {
		t.Run(modeName(umask), func(t *testing.T) {
			previous := syscall.Umask(umask)
			defer syscall.Umask(previous)

			// A fixture that must be GROUP-READABLE: this is the mode the
			// production reader is required to refuse.
			path := writeTrustFile(t, t.TempDir(), pub, 0o640, "")

			info, err := os.Stat(path)
			if err != nil {
				t.Fatalf("stat fixture: %v", err)
			}
			if got := info.Mode().Perm(); got != 0o640 {
				t.Fatalf("fixture mode %#o under umask %#o, want 0640: the umask decided "+
					"the fixture, so the test below would assert nothing", got, umask)
			}

			// The rejection path the fixture exists for, driven through the
			// production reader rather than a copy of its rule.
			_, err = secretfile.Read(path)
			if err == nil {
				t.Fatal("a group-readable secret file was accepted by the production reader")
			}
			if !strings.Contains(err.Error(), "group") {
				t.Fatalf("the refusal does not name the mode problem: %v", err)
			}
		})
	}
}

// The same fixture under the two umasks produces the SAME result: permission
// behavior is a property of the code, not of the environment that ran it.
func TestFixtureModeResultIsStableAcrossUmask(t *testing.T) {
	pub, _ := newSigningKey(t)
	results := make([]string, 0, 2)
	for _, umask := range []int{0o077, 0o022} {
		previous := syscall.Umask(umask)
		path := writeTrustFile(t, t.TempDir(), pub, 0o640, "")
		_, err := secretfile.Read(path)
		syscall.Umask(previous)
		if err == nil {
			results = append(results, "accepted")
			continue
		}
		results = append(results, err.Error())
	}
	if results[0] != results[1] {
		t.Fatalf("the same fixture behaved differently under the two umasks: %q vs %q",
			results[0], results[1])
	}
}

func modeName(umask int) string {
	return fmt.Sprintf("umask_%03o", umask)
}
