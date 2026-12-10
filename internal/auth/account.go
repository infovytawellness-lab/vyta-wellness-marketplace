// Package auth manages marketplace accounts and sign-in methods.
package auth

import (
	"net/mail"
	"regexp"
	"strings"
	"unicode/utf8"
)

type Account struct {
	ID               string  `json:"id"`
	Email            string  `json:"email"`
	Username         *string `json:"username"`
	FirstName        string  `json:"first_name"`
	LastName         string  `json:"last_name"`
	Address          string  `json:"address"`
	PhoneNumber      string  `json:"phone_number"`
	EmiratesIDOnFile bool    `json:"emirates_id_on_file"`
	ProfileComplete  bool    `json:"profile_complete"`
	Role             string  `json:"role"`
	Blocked          bool    `json:"-"`
}

type ProfileInput struct {
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Address     string `json:"address"`
	PhoneNumber string `json:"phone_number"`
	EmiratesID  string `json:"emirates_id"`
}

type CredentialsInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type RegisterInput struct {
	ProfileInput
	CredentialsInput
	Email string `json:"email"`
}

var (
	usernamePattern   = regexp.MustCompile(`^[a-z0-9_]{3,32}$`)
	phonePattern      = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)
	emiratesIDPattern = regexp.MustCompile(`^(784[0-9]{12}|784-[0-9]{4}-[0-9]{7}-[0-9])$`)
)

func normalizeEmail(s string) (string, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	addr, err := mail.ParseAddress(s)
	return s, err == nil && addr.Address == s && len(s) <= 254
}

func normalizeUsername(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

func (in *CredentialsInput) validate(fields map[string]string) {
	in.Username = normalizeUsername(in.Username)
	if !usernamePattern.MatchString(in.Username) {
		fields["username"] = "must contain 3–32 letters, digits or underscores"
	}
	if !validPassword(in.Password) {
		fields["password"] = "must contain at least 15 characters and at most 256 bytes"
	}
}

func validPassword(s string) bool { return len(s) <= 256 && utf8.RuneCountInString(s) >= 15 }

// validate checks profile fields. When emiratesIDOptional is true an empty Emirates ID is
// accepted (registration, or an ID already on file); a non-empty one is always format-checked.
func (in *ProfileInput) validate(fields map[string]string, emiratesIDOptional bool) {
	for _, f := range []struct {
		key   string
		value *string
		max   int
	}{
		{"first_name", &in.FirstName, 100},
		{"last_name", &in.LastName, 100},
		{"address", &in.Address, 500},
	} {
		*f.value = strings.TrimSpace(*f.value)
		if *f.value == "" || strings.ContainsRune(*f.value, 0) || utf8.RuneCountInString(*f.value) > f.max {
			fields[f.key] = "is required and must be within the field length limit"
		}
	}
	in.PhoneNumber = strings.TrimSpace(in.PhoneNumber)
	if !phonePattern.MatchString(in.PhoneNumber) {
		fields["phone_number"] = "must use international format, e.g. +971501234567"
	}
	in.EmiratesID = strings.TrimSpace(in.EmiratesID)
	if in.EmiratesID == "" && emiratesIDOptional {
		return
	}
	if !emiratesIDPattern.MatchString(in.EmiratesID) {
		fields["emirates_id"] = "must have 15 digits starting with 784 (hyphens optional)"
		return
	}
	in.EmiratesID = strings.ReplaceAll(in.EmiratesID, "-", "")
}
