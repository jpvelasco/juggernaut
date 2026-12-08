package keychain_test

import (
	"strings"
	"testing"
)

// TestUniqueService pins the isolation contract for keychain tests: every call
// yields a distinct, backend-safe service name, so no test can observe another
// test's (or the availability probe's) entry.
func TestUniqueService(t *testing.T) {
	a := uniqueService(t, "store")
	b := uniqueService(t, "store")
	if a == b {
		t.Errorf("uniqueService returned %q twice; every call must be distinct", a)
	}
	if p := uniqueService(t, "probe"); p == a || p == b {
		t.Errorf("probe service %q collides with a store service", p)
	}

	t.Run("sub/with spaces:and\\separators", func(t *testing.T) {
		got := uniqueService(t, "store")
		if strings.ContainsAny(got, " /\\:") {
			t.Errorf("service %q contains a character unsafe for keychain targets", got)
		}
		if len(got) > 100 {
			t.Errorf("service %q is %d bytes; keep it well under the Windows 512-byte target limit", got, len(got))
		}
	})
}

// TestProbeLeavesStoreUnderTestUntouched is the regression test for the
// Windows flake where TestGetMissing read back "probe": the availability probe
// must never write to the service the test is about to assert is empty.
func TestProbeLeavesStoreUnderTestUntouched(t *testing.T) {
	s := testStore(t)
	skipIfUnavailable(t)

	got, err := s.Get()
	if err != nil {
		t.Fatalf("Get() on a store the probe never touched: %v", err)
	}
	if got != "" {
		t.Errorf("store under test holds %q after the availability probe; the probe must use its own service", got)
	}
}
