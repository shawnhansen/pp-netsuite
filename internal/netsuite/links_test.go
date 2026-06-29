package netsuite

import "testing"

func TestRecordURL(t *testing.T) {
	got, ok := RecordURL("https://system.netsuite.com/", "sales order", "123")
	if !ok {
		t.Fatal("expected sales order URL")
	}
	want := "https://system.netsuite.com/app/accounting/transactions/salesord.nl?id=123"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
