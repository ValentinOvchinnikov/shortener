package auth

import (
	"net/http/httptest"
	"testing"
)

func TestNewUserID(t *testing.T) {
	ids := make(map[string]bool)
	for i := 0; i < 100; i++ {
		id := NewUserID()
		if id == "" {
			t.Fatal("user id is empty")
		}
		if ids[id] {
			t.Fatalf("duplicate user id: %s", id)
		}
		ids[id] = true
	}
}

func TestSignUserID(t *testing.T) {
	if SignUserID("user-1") != SignUserID("user-1") {
		t.Error("подпись одного и того же ID должна быть одинаковой")
	}
	if SignUserID("user-1") == SignUserID("user-2") {
		t.Error("подписи разных ID не должны совпадать")
	}
}

func TestCheckSignature(t *testing.T) {
	sig := SignUserID("42")

	if !CheckSignature("42", sig) {
		t.Error("корректная подпись должна проходить проверку")
	}
	if CheckSignature("43", sig) {
		t.Error("подпись чужого ID не должна проходить проверку")
	}
	if CheckSignature("42", "0"+sig[1:]) {
		t.Error("изменённая подпись не должна проходить проверку")
	}
	if CheckSignature("42", "") {
		t.Error("пустая подпись не должна проходить проверку")
	}
}

func TestParseCookieValue(t *testing.T) {
	sig := SignUserID("42")

	tests := []struct {
		name       string
		value      string
		wantUserID string
		wantSig    string
		wantErr    bool
	}{
		{"valid", "42:" + sig, "42", sig, false},
		{"empty value", "", "", "", true},
		{"no separator", "42abc", "", "", true},
		{"no user id", ":" + sig, "", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userID, signature, err := ParseCookieValue(tt.value)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ParseCookieValue(%q) err = nil, want error", tt.value)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseCookieValue(%q): %v", tt.value, err)
			}
			if userID != tt.wantUserID || signature != tt.wantSig {
				t.Errorf("ParseCookieValue(%q) = %q, %q; want %q, %q",
					tt.value, userID, signature, tt.wantUserID, tt.wantSig)
			}
		})
	}
}

func TestSetCookie(t *testing.T) {
	rec := httptest.NewRecorder()

	SetCookie(rec, "7")

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies = %v, want exactly one", cookies)
	}
	cookie := cookies[0]
	if cookie.Name != CookieName {
		t.Errorf("cookie name = %q, want %q", cookie.Name, CookieName)
	}
	if cookie.Path != "/" {
		t.Errorf("cookie path = %q, want \"/\"", cookie.Path)
	}

	userID, signature, err := ParseCookieValue(cookie.Value)
	if err != nil {
		t.Fatalf("parse cookie value %q: %v", cookie.Value, err)
	}
	if userID != "7" {
		t.Errorf("userID = %q, want %q", userID, "7")
	}
	if !CheckSignature(userID, signature) {
		t.Error("подпись cookie из SetCookie должна проходить проверку")
	}
}
