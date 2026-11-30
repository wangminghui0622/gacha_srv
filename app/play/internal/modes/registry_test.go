package modes_test

import (
	"testing"

	"gacha_srv/app/play/internal/modes"
	"gacha_srv/app/play/internal/playpool"
)

func TestRuntimeRegistryCoversModes(t *testing.T) {
	for _, mode := range []string{
		"memorymatch", "gashapon", "fullcar", "combochain", "dig", "groupbuy",
	} {
		ops, ok := modes.Runtime(mode)
		if !ok {
			t.Fatalf("mode %s missing runtime ops", mode)
		}
		if ops.Disable == nil || ops.Reset == nil || ops.Delete == nil || ops.Materialize == nil || ops.Validate == nil {
			t.Fatalf("mode %s has incomplete runtime ops", mode)
		}
	}
	if _, ok := modes.Runtime("unknown"); ok {
		t.Fatal("unknown mode should not be registered")
	}
	for _, code := range modes.Codes() {
		if !playpool.ValidMode(code) {
			t.Fatalf("mode %s missing from playpool.ValidMode", code)
		}
	}
}
