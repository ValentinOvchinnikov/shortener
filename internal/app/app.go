// Пакет app реализует HTTP-хендлеры сервиса сокращения URL.
package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"

	"shortener/internal/auth"
	"shortener/internal/storage"
)

// App — сервис сокращения URL.
type App struct {
	storage *storage.Storage
	baseURL string // адрес сервиса, из которого строятся короткие ссылки
}

// New создаёт сервис. baseURL — адрес, по которому сервис доступен,
// например http://localhost:8080.
func New(baseURL string) *App {
	return &App{
		storage: storage.New(),
		baseURL: baseURL,
	}
}

// Routes возвращает http.Handler со всеми маршрутами сервиса.
func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/shorten", a.handleShorten)
	mux.HandleFunc("GET /api/user/urls", a.handleUserURLs)
	mux.HandleFunc("GET /{id}", a.handleRedirect)
	return mux
}

// handleShorten сокращает URL из тела запроса {"url": "..."} и возвращает
// короткую ссылку в поле result. Пользователь определяется по cookie;
// если cookie нет или она не проходит проверку, выдаётся новая.
func (a *App) handleShorten(w http.ResponseWriter, r *http.Request) {
	var req shortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	if req.URL == "" {
		http.Error(w, `field "url" must not be empty`, http.StatusBadRequest)
		return
	}

	userID := a.currentUser(w, r)
	shortID := a.storage.SaveURL(userID, req.URL)

	writeJSON(w, http.StatusCreated, shortenResponse{Result: a.baseURL + "/" + shortID})
}

// handleRedirect перенаправляет на оригинальный URL по короткому
// идентификатору. Для неизвестного идентификатора — 404 Not Found.
func (a *App) handleRedirect(w http.ResponseWriter, r *http.Request) {
	shortID := r.PathValue("id")
	originalURL, ok := a.storage.OriginalURL(shortID)
	if !ok {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, originalURL, http.StatusTemporaryRedirect)
}

// handleUserURLs возвращает все URL, которые сокращал текущий пользователь.
func (a *App) handleUserURLs(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(auth.CookieName)
	if errors.Is(err, http.ErrNoCookie) {
		// Cookie нет: пользователь новый, выдаём cookie. Сокращённых
		// URL у него ещё нет, поэтому возвращаем 204 No Content.
		a.newUser(w)
		w.WriteHeader(http.StatusNoContent)
		return
	}

	userID, signature, err := auth.ParseCookieValue(cookie.Value)
	if err != nil {
		// Cookie есть, но ID пользователя в ней нет.
		http.Error(w, "invalid user cookie", http.StatusUnauthorized)
		return
	}
	if !auth.CheckSignature(userID, signature) {
		// Подпись не прошла проверку: пользователь считается новым,
		// сокращённых URL у него нет — возвращаем 204 No Content.
		a.newUser(w)
		w.WriteHeader(http.StatusNoContent)
		return
	}

	urls := a.storage.UserURLs(userID)
	if len(urls) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	response := make([]userURLResponse, 0, len(urls))
	for _, u := range urls {
		response = append(response, userURLResponse{
			ShortURL:    a.baseURL + "/" + u.ShortID,
			OriginalURL: u.OriginalURL,
		})
	}
	writeJSON(w, http.StatusOK, response)
}

// currentUser возвращает ID пользователя из проверенной cookie.
// Если cookie нет или она не проходит проверку подлинности, пользователь
// считается новым: для него генерируется ID и выдаётся cookie.
func (a *App) currentUser(w http.ResponseWriter, r *http.Request) string {
	if cookie, err := r.Cookie(auth.CookieName); err == nil {
		if userID, signature, err := auth.ParseCookieValue(cookie.Value); err == nil &&
			auth.CheckSignature(userID, signature) {
			return userID
		}
	}
	return a.newUser(w)
}

// newUser создаёт пользователя: генерирует уникальный ID и выдаёт
// ему подписанную cookie. Возвращает ID нового пользователя.
func (a *App) newUser(w http.ResponseWriter) string {
	userID := auth.NewUserID()
	auth.SetCookie(w, userID)
	return userID
}

// shortenRequest — тело запроса на сокращение URL.
type shortenRequest struct {
	URL string `json:"url"`
}

// shortenResponse — ответ на сокращение URL.
type shortenResponse struct {
	Result string `json:"result"`
}

// userURLResponse — ссылка пользователя в ответе GET /api/user/urls.
type userURLResponse struct {
	ShortURL    string `json:"short_url"`
	OriginalURL string `json:"original_url"`
}

// writeJSON кодирует v в JSON и пишет ответ с указанным статусом.
func writeJSON(w http.ResponseWriter, status int, v any) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(v); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(buf.Bytes())
}
