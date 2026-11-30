package modes_test

import (
	"testing"

	"gacha_srv/app/play/internal/modes"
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
}
