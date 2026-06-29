package config

import "testing"

func TestDeriveRESTBaseURL(t *testing.T) {
	got := DeriveRESTBaseURL("1234567_SB1")
	want := "https://1234567-sb1.suitetalk.api.netsuite.com/services/rest"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestNormalizeRESTBaseURL(t *testing.T) {
	got := NormalizeRESTBaseURL("https://1234567.suitetalk.api.netsuite.com")
	want := "https://1234567.suitetalk.api.netsuite.com/services/rest"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
