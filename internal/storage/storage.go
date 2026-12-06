package storage

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MemoryStorage struct {
	mu    sync.RWMutex
	links map[string]string
}

type PostgresStorage struct {
	pool *pgxpool.Pool
}

func NewPostgresStorage(pool *pgxpool.Pool) *PostgresStorage {
	return &PostgresStorage{
		pool: pool,
	}
}

func (s *PostgresStorage) Get(ctx context.Context, code string) (string, bool, error) {
	const query = "SELECT orig_link FROM links WHERE code = $1"

	var originalUrl string
	err := s.pool.QueryRow(ctx, query, code).Scan(&originalUrl)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", false, nil
		}
		return "", false, err
	}
	return originalUrl, true, nil
}

func (s *PostgresStorage) Save(ctx context.Context, link string) (string, error) {
	const (
		maxAttempts = 5
		query       = "INSERT INTO links (code, orig_link) VALUES ($1, $2)"
	)

	for i := 0; i < maxAttempts; i++ {
		createCode := generatorCode()
		_, err := s.pool.Exec(ctx, query, createCode, link)
		var pgErr *pgconn.PgError

		if err != nil {
			if errors.As(err, &pgErr) {
				if pgErr.Code == "23505" {
					continue
				}
			}
			textErr := fmt.Errorf("сохранение ссылки: %w", err)
			return "", textErr
		}
		return createCode, nil
	}
	return "", errors.New("не удалось подобрать уникальный код")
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
