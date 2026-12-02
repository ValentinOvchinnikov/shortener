// Пакет storage хранит сокращённые URL в памяти процесса.
package storage

import (
	"crypto/rand"
	"sync"
)

// shortIDLength — длина короткого идентификатора ссылки.
const shortIDLength = 8

// alphabet — символы, из которых состоят короткие идентификаторы.
const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// UserURL — сокращённая пользователем ссылка.
type UserURL struct {
	ShortID     string // короткий идентификатор
	OriginalURL string // оригинальный URL
}

// Storage — потокобезопасное хранилище ссылок в памяти.
type Storage struct {
	mu       sync.RWMutex
	urls     map[string]string    // короткий идентификатор -> оригинальный URL
	userURLs map[string][]UserURL // ID пользователя -> его ссылки
}

// New создаёт пустое хранилище.
func New() *Storage {
	return &Storage{
		urls:     make(map[string]string),
		userURLs: make(map[string][]UserURL),
	}
}

// SaveURL сокращает URL: генерирует уникальный короткий идентификатор,
// запоминает связь с оригинальным URL и привязывает ссылку к пользователю.
// Возвращает короткий идентификатор.
func (s *Storage) SaveURL(userID, originalURL string) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := s.newShortID()
	s.urls[id] = originalURL
	s.userURLs[userID] = append(s.userURLs[userID], UserURL{
		ShortID:     id,
		OriginalURL: originalURL,
	})
	return id
}

// OriginalURL возвращает оригинальный URL по короткому идентификатору.
func (s *Storage) OriginalURL(shortID string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	originalURL, ok := s.urls[shortID]
	return originalURL, ok
}

// UserURLs возвращает все ссылки, созданные пользователем.
func (s *Storage) UserURLs(userID string) []UserURL {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Возвращаем копию, чтобы вызывающий код не менял внутренний срез.
	return append([]UserURL(nil), s.userURLs[userID]...)
}

// newShortID генерирует случайный короткий идентификатор, уникальный
// на текущий момент. Должен вызываться только при удержанной блокировке.
func (s *Storage) newShortID() string {
	buf := make([]byte, shortIDLength)
	for {
		// crypto/rand.Read на поддерживаемых платформах не возвращает ошибку.
		if _, err := rand.Read(buf); err != nil {
			panic("crypto/rand failed: " + err.Error())
		}
		for i, b := range buf {
			buf[i] = alphabet[int(b)%len(alphabet)]
		}
		if _, exists := s.urls[string(buf)]; !exists {
			return string(buf)
		}
	}
}
