package auth

import "testing"

func TestProfileValidateEmiratesIDOptional(t *testing.T) {
	base := ProfileInput{FirstName: "Sanuth", LastName: "Rathnayaka", Address: "Sri Lanka", PhoneNumber: "+94766252088"}

	optional := map[string]string{}
	in := base
	in.validate(optional, true)
	if len(optional) != 0 {
		t.Fatalf("empty Emirates ID should be accepted when optional, got %v", optional)
	}

	required := map[string]string{}
	in = base
	in.validate(required, false)
	if _, ok := required["emirates_id"]; !ok {
		t.Fatal("empty Emirates ID should be rejected when required")
	}

	invalid := map[string]string{}
	in = base
	in.EmiratesID = "123"
	in.validate(invalid, true)
	if _, ok := invalid["emirates_id"]; !ok {
		t.Fatal("a malformed Emirates ID must still be rejected when optional")
	}

	valid := map[string]string{}
	in = base
	in.EmiratesID = "784-2000-0000000-1"
	in.validate(valid, true)
	if len(valid) != 0 || in.EmiratesID != "784200000000001" {
		t.Fatalf("valid Emirates ID should pass and be normalised, got %v %q", valid, in.EmiratesID)
	}
}
