package safety

import "testing"

func TestRequireReadOnlyAcceptsSelect(t *testing.T) {
	if err := RequireReadOnly("SELECT id FROM transaction WHERE ROWNUM <= 10"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRequireReadOnlyRejectsUpdate(t *testing.T) {
	if err := RequireReadOnly("UPDATE transaction SET memo = 'x'"); err == nil {
		t.Fatal("expected update to be rejected")
	}
}

func TestCheckIgnoresKeywordInsideString(t *testing.T) {
	report := Check("SELECT 'update' AS word FROM transaction WHERE ROWNUM <= 1")
	if !report.OK {
		t.Fatalf("expected ok report: %#v", report)
	}
}

func TestCheckRejectsMultipleStatements(t *testing.T) {
	report := Check("SELECT id FROM transaction; SELECT id FROM customer")
	if report.OK {
		t.Fatal("expected multiple statements to be rejected")
	}
}
