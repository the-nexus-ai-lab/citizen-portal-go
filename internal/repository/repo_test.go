package repository

import "testing"

func TestIntPtr(t *testing.T) {
	v := intPtr(42)
	if v == nil {
		t.Fatal("expected non-nil pointer")
	}
	if *v != 42 {
		t.Errorf("expected 42, got %d", *v)
	}
}
