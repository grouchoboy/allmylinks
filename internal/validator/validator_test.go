package validator

import "testing"

func TestValidatorValid(t *testing.T) {
	v := New()
	if !v.Valid() {
		t.Errorf("Valid() = false; want true when there are no errors")
	}

	v.Errors["email"] = "must be provided"
	if v.Valid() {
		t.Errorf("Valid() = true; want false when there are errors")
	}
}
