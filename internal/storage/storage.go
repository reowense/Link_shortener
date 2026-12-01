package storage

import (
	"context"
	"math/rand/v2"
	"sync"
)

type MemoryStorage struct {
	mu    sync.RWMutex
	links map[string]string
}

func NewMemory() *MemoryStorage {
	return &MemoryStorage{links: make(map[string]string)}
}

func (s *MemoryStorage) Get(ctx context.Context, code string) (string, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.links[code]

	return value, ok, nil
}

func (s *MemoryStorage) Save(ctx context.Context, link string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	codeUrl := generatorCode()

	_, ok := s.links[codeUrl]
	for ok {
		codeUrl = generatorCode()
		_, ok = s.links[codeUrl]
	}

	s.links[codeUrl] = link
	return codeUrl, nil
}

const length = 8

func generatorCode() string {
	alphabet := []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")

	result := make([]rune, length)

	for i := 0; i < length; i++ {
		randomIndex := rand.IntN(len(alphabet))
		result[i] = alphabet[randomIndex]
	}
	return string(result)
}
