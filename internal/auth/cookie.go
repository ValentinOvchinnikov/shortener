// Пакет auth определяет пользователя по подписанной cookie.
//
// Значение cookie имеет формат "userID:signature", где signature —
// подпись HMAC-SHA256 от ID пользователя, закодированная в hex.
package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
)

// CookieName — имя cookie, по которой сервис узнаёт пользователя.
const CookieName = "user_id"

// secretKey — ключ подписи. В учебном проекте его допустимо хранить в коде;
// в реальных сервисах секреты хранят вне репозитория.
const secretKey = "super-secret-key"

// ErrNoUserID означает, что cookie есть, но ID пользователя из неё извлечь
// нельзя: значение пустое или не в формате "userID:signature".
var ErrNoUserID = errors.New("cookie has no user id")

// NewUserID генерирует уникальный ID нового пользователя.
func NewUserID() string {
	buf := make([]byte, 16)
	// crypto/rand.Read на поддерживаемых платформах не возвращает ошибку.
	if _, err := rand.Read(buf); err != nil {
		panic("crypto/rand failed: " + err.Error())
	}
	return hex.EncodeToString(buf)
}

// SignUserID возвращает подпись HMAC-SHA256 ID пользователя в hex.
func SignUserID(userID string) string {
	h := hmac.New(sha256.New, []byte(secretKey))
	h.Write([]byte(userID))
	return hex.EncodeToString(h.Sum(nil))
}

// CheckSignature проверяет подпись ID пользователя.
func CheckSignature(userID, signature string) bool {
	return hmac.Equal([]byte(SignUserID(userID)), []byte(signature))
}

// SetCookie подписывает ID пользователя и добавляет cookie в ответ.
func SetCookie(w http.ResponseWriter, userID string) {
	http.SetCookie(w, &http.Cookie{
		Name:  CookieName,
		Value: userID + ":" + SignUserID(userID),
		Path:  "/",
	})
}

// ParseCookieValue разбирает значение cookie на ID пользователя и подпись.
// Если значение пустое или не в формате "userID:signature", возвращается
// ошибка ErrNoUserID.
func ParseCookieValue(value string) (userID, signature string, err error) {
	id, sig, found := strings.Cut(value, ":")
	if !found || id == "" {
		return "", "", ErrNoUserID
	}
	return id, sig, nil
}
