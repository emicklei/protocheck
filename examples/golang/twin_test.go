package golang

import (
	"testing"
)

func TestTwinValidation(t *testing.T) {
	tests := []struct {
		name      string
		twin      *Twin
		wantError bool
	}{
		{name: "no pet", twin: new(Twin), wantError: true},
		{name: "cat set", twin: &Twin{Cat: &Pet{Kind: "cat", Name: "Fluffy"}}, wantError: false},
		{name: "dog set", twin: &Twin{Dog: &Pet{Kind: "dog", Name: "Rover"}}, wantError: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := tt.twin.Validate()
			if tt.wantError && errs == nil {
				t.Error("expected validation errors, got nil")
			}
			if !tt.wantError && errs != nil {
				t.Errorf("expected no validation errors, got %v", errs)
			}
		})
	}
}
