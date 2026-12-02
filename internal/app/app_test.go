package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"shortener/internal/auth"
)

// testBaseURL — базовый адрес сервиса в тестах.
const testBaseURL = "http://localhost:8080"

func newHandler() http.Handler {
	return New(testBaseURL).Routes()
}

// shorten отправляет запрос на сокращение URL и возвращает ответ сервиса.
func shorten(t *testing.T, h http.Handler, originalURL string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()

	body, err := json.Marshal(shortenRequest{URL: originalURL})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/shorten", bytes.NewReader(body))
	for _, c := range cookies {
		req.AddCookie(c)
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// get выполняет GET-запрос к сервису.
func get(t *testing.T, h http.Handler, path string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, path, nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// userCookie возвращает cookie пользователя из ответа сервиса.
func userCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()

	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.CookieName {
			return c
		}
	}
	t.Fatal("сервис не выдал cookie пользователю")
	return nil
}

// decodeShorten разбирает ответ POST /api/shorten.
func decodeShorten(t *testing.T, rec *httptest.ResponseRecorder) shortenResponse {
	t.Helper()

	var resp shortenResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode shorten response %q: %v", rec.Body.String(), err)
	}
	return resp
}

// decodeUserURLs разбирает ответ GET /api/user/urls.
func decodeUserURLs(t *testing.T, rec *httptest.ResponseRecorder) []userURLResponse {
	t.Helper()

	var urls []userURLResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &urls); err != nil {
		t.Fatalf("decode user urls response %q: %v", rec.Body.String(), err)
	}
	return urls
}

func TestShortenCreatesShortURL(t *testing.T) {
	h := newHandler()

	rec := shorten(t, h, "https://example.com/long/path")

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
	}
	resp := decodeShorten(t, rec)
	if !strings.HasPrefix(resp.Result, testBaseURL+"/") {
		t.Errorf("result %q must start with %q", resp.Result, testBaseURL+"/")
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Errorf("content-type = %q, want application/json", ct)
	}
}

func TestShortenInvalidRequests(t *testing.T) {
	h := newHandler()

	tests := []string{`not json`, `{}`, `{"url": ""}`}
	for _, body := range tests {
		req := httptest.NewRequest(http.MethodPost, "/api/shorten", strings.NewReader(body))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("body %q: status = %d, want %d", body, rec.Code, http.StatusBadRequest)
		}
	}
}

func TestNewUserGetsSignedCookie(t *testing.T) {
	h := newHandler()

	rec := shorten(t, h, "https://example.com")
	cookie := userCookie(t, rec)

	userID, signature, err := auth.ParseCookieValue(cookie.Value)
	if err != nil {
		t.Fatalf("parse cookie value %q: %v", cookie.Value, err)
	}
	if userID == "" {
		t.Error("cookie должна содержать ID пользователя")
	}
	if !auth.CheckSignature(userID, signature) {
		t.Error("подпись cookie не прошла проверку")
	}
}

func TestRedirect(t *testing.T) {
	h := newHandler()

	original := "https://example.com/some/long/path"
	resp := decodeShorten(t, shorten(t, h, original))
	shortPath := strings.TrimPrefix(resp.Result, testBaseURL)

	rec := get(t, h, shortPath)

	if rec.Code != http.StatusTemporaryRedirect {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusTemporaryRedirect)
	}
	if loc := rec.Header().Get("Location"); loc != original {
		t.Errorf("location = %q, want %q", loc, original)
	}
}

func TestRedirectUnknownID(t *testing.T) {
	h := newHandler()

	rec := get(t, h, "/nosuchid")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestUserURLs(t *testing.T) {
	h := newHandler()

	rec := shorten(t, h, "https://example.com/first")
	cookie := userCookie(t, rec)
	shorten(t, h, "https://example.com/second", cookie)

	rec = get(t, h, "/api/user/urls", cookie)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	urls := decodeUserURLs(t, rec)
	if len(urls) != 2 {
		t.Fatalf("len(urls) = %d, want 2", len(urls))
	}
	if urls[0].OriginalURL != "https://example.com/first" ||
		urls[1].OriginalURL != "https://example.com/second" {
		t.Errorf("unexpected urls: %+v", urls)
	}
	for _, u := range urls {
		if !strings.HasPrefix(u.ShortURL, testBaseURL+"/") {
			t.Errorf("short_url %q must start with %q", u.ShortURL, testBaseURL+"/")
		}
	}
}

func TestUserURLsEmptyForNewUser(t *testing.T) {
	h := newHandler()

	rec := get(t, h, "/api/user/urls")

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
	userCookie(t, rec) // новому пользователю при этом выдаётся cookie
}

func TestUserURLsWithoutUserIDInCookie(t *testing.T) {
	h := newHandler()

	for _, value := range []string{"", "garbage-without-separator", ":"} {
		rec := get(t, h, "/api/user/urls", &http.Cookie{Name: auth.CookieName, Value: value})
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("cookie %q: status = %d, want %d", value, rec.Code, http.StatusUnauthorized)
		}
	}
}

func TestTamperedCookieNotAccepted(t *testing.T) {
	h := newHandler()

	rec := shorten(t, h, "https://example.com/mine")
	cookie := userCookie(t, rec)

	// Подменяем подпись в валидной cookie.
	userID, _, err := auth.ParseCookieValue(cookie.Value)
	if err != nil {
		t.Fatalf("parse cookie value %q: %v", cookie.Value, err)
	}
	forged := *cookie
	forged.Value = userID + ":" + strings.Repeat("0", 64)

	rec = get(t, h, "/api/user/urls", &forged)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d: ссылки по подделанной cookie выдавать нельзя",
			rec.Code, http.StatusNoContent)
	}
	fresh := userCookie(t, rec)
	if _, _, err := auth.ParseCookieValue(fresh.Value); err != nil {
		t.Errorf("новая cookie невалидна: %v", err)
	}
}

func TestUsersSeeOnlyOwnURLs(t *testing.T) {
	h := newHandler()

	recA := shorten(t, h, "https://example.com/alice")
	cookieA := userCookie(t, recA)
	shorten(t, h, "https://example.com/bob") // сокращает другой пользователь

	rec := get(t, h, "/api/user/urls", cookieA)

	urls := decodeUserURLs(t, rec)
	if len(urls) != 1 {
		t.Fatalf("len(urls) = %d, want 1", len(urls))
	}
	if urls[0].OriginalURL != "https://example.com/alice" {
		t.Errorf("original_url = %q, want %q", urls[0].OriginalURL, "https://example.com/alice")
	}
}
