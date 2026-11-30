package playpool

import "testing"

func TestStatusName(t *testing.T) {
	cases := map[int64]string{
		StatusDraft:   "DRAFT",
		StatusLive:    "LIVE",
		StatusOffline: "OFFLINE",
		StatusVoid:    "VOID",
		0:             "UNKNOWN",
	}
	for status, want := range cases {
		if got := StatusName(status); got != want {
			t.Fatalf("StatusName(%d)=%s want %s", status, got, want)
		}
	}
}
