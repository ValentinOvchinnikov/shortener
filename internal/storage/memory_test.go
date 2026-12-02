package storage

import (
	"sync"
	"testing"
)

func TestSaveURLOriginalURL(t *testing.T) {
	s := New()

	id := s.SaveURL("user-1", "https://example.com")
	if id == "" {
		t.Fatal("короткий идентификатор пуст")
	}

	originalURL, ok := s.OriginalURL(id)
	if !ok || originalURL != "https://example.com" {
		t.Errorf("OriginalURL(%q) = %q, %v; want %q, true", id, originalURL, ok, "https://example.com")
	}

	if _, ok := s.OriginalURL("missing"); ok {
		t.Error("неизвестный идентификатор не должен находиться")
	}
}

func TestSaveURLGeneratesUniqueIDs(t *testing.T) {
	s := New()

	seen := make(map[string]bool)
	for i := 0; i < 1000; i++ {
		id := s.SaveURL("user-1", "https://example.com")
		if seen[id] {
			t.Fatalf("дубликат короткого идентификатора: %s", id)
		}
		seen[id] = true
	}
}

func TestUserURLs(t *testing.T) {
	s := New()

	s.SaveURL("user-1", "https://example.com/1")
	s.SaveURL("user-1", "https://example.com/2")
	s.SaveURL("user-2", "https://example.com/3")

	urls := s.UserURLs("user-1")
	if len(urls) != 2 {
		t.Fatalf("len(UserURLs(user-1)) = %d, want 2", len(urls))
	}
	// Ссылки возвращаются в порядке создания.
	if urls[0].OriginalURL != "https://example.com/1" || urls[1].OriginalURL != "https://example.com/2" {
		t.Errorf("unexpected urls: %+v", urls)
	}
	if id, ok := s.OriginalURL(urls[0].ShortID); !ok || id != urls[0].OriginalURL {
		t.Errorf("ShortID из UserURLs не находится в хранилище: %+v", urls[0])
	}

	if got := s.UserURLs("user-2"); len(got) != 1 {
		t.Errorf("len(UserURLs(user-2)) = %d, want 1", len(got))
	}
	if got := s.UserURLs("user-3"); len(got) != 0 {
		t.Errorf("len(UserURLs(user-3)) = %d, want 0", len(got))
	}
}

func TestConcurrentAccess(t *testing.T) {
	s := New()

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.SaveURL("user", "https://example.com")
			s.UserURLs("user")
			s.OriginalURL("x")
		}()
	}
	wg.Wait()

	if got := len(s.UserURLs("user")); got != 50 {
		t.Errorf("len(UserURLs(user)) = %d, want 50", got)
	}
}
