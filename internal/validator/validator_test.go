package validator

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestValidatorValid(t *testing.T) {
	t.Parallel()

	v := New()
	if !v.Valid() {
		t.Errorf("Valid() = false; want true when there are no errors")
	}

	v.Errors["email"] = "must be provided"
	if v.Valid() {
		t.Errorf("Valid() = true; want false when there are errors")
	}
}

func TestValidatorAddError(t *testing.T) {
	t.Parallel()

	v := New()
	v.AddError("email", "must be provided")

	want := map[string]string{"email": "must be provided"}
	if diff := cmp.Diff(want, v.Errors); diff != "" {
		t.Errorf("Errors mismatch (-want +got):\n%s", diff)
	}

	v.AddError("email", "must be a valid email address")
	if diff := cmp.Diff(want, v.Errors); diff != "" {
		t.Errorf("Errors mismatch after duplicate key (-want +got):\n%s", diff)
	}
}

func TestValidatorCheck(t *testing.T) {
	t.Parallel()

	v := New()
	v.Check(true, "email", "must be provided")
	if diff := cmp.Diff(map[string]string{}, v.Errors); diff != "" {
		t.Errorf("Errors mismatch when Check receives true (-want +got):\n%s", diff)
	}

	v.Check(false, "email", "must be provided")
	want := map[string]string{"email": "must be provided"}
	if diff := cmp.Diff(want, v.Errors); diff != "" {
		t.Errorf("Errors mismatch when Check receives false (-want +got):\n%s", diff)
	}
}

func TestNotBlank(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value string
		want  bool
	}{
		{name: "empty string", value: "", want: false},
		{name: "spaces only", value: "   ", want: false},
		{name: "tabs and newlines", value: "\t\n ", want: false},
		{name: "non-empty string", value: "hello", want: true},
		{name: "padded string", value: "  hello  ", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NotBlank(tt.value); got != tt.want {
				t.Errorf("NotBlank(%q) = %v; want %v", tt.value, got, tt.want)
			}
		})
	}
}
