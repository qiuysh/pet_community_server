package tests

import (
	"testing"

	"pet-community/types"
)

func TestNormalizePostCoordinates(t *testing.T) {
	lat, lng := 31.2, 121.5
	if err := types.NormalizePostCoordinates(&lat, &lng); err != nil {
		t.Fatalf("valid coords rejected: %v", err)
	}
	if err := types.NormalizePostCoordinates(nil, nil); err != nil {
		t.Fatalf("both nil should be ok: %v", err)
	}
	if err := types.NormalizePostCoordinates(&lat, nil); err == nil {
		t.Fatal("one-sided coords should fail")
	}
	bad := 200.0
	if err := types.NormalizePostCoordinates(&lat, &bad); err == nil {
		t.Fatal("out-of-range lng should fail")
	}
}
