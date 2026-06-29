package safety

import "testing"

func TestHasOrderBy(t *testing.T) {
	if !HasOrderBy("SELECT id FROM t ORDER BY id") {
		t.Fatal("expected true for real ORDER BY")
	}
	if HasOrderBy("SELECT id FROM t WHERE note = 'ORDER BY x'") {
		t.Fatal("string literal should not count as ORDER BY")
	}
	if HasOrderBy("SELECT id FROM t WHERE x = 1") {
		t.Fatal("expected false when no ORDER BY")
	}
}
