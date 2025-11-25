package cache

import (
	"context"
	"fmt"
	"reel-bloom/internal/store"
	"time"

	"github.com/go-redis/redis/v8"
)

type RefreshTokenStore interface {
	Store(ctx context.Context, jti string, userID any, ttl time.Duration) error
	IsActive(ctx context.Context, jti string) (bool, error)
	Revoke(ctx context.Context, jti string) error
}
type Seen interface {
	// Bloom-like ops; if RedisBloom not present, fallback to SETs.
	Add(ctx context.Context, userID int64, reelID int64) error
	Exists(ctx context.Context, userID int64, reelID int64) (bool, error)
}
type Users interface {
	Get(context.Context, int64) (*store.User, error)
	Set(context.Context, *store.User) error
	Delete(context.Context, int64)
}
type Storage struct {
	Users         Users
	RefreshTokens RefreshTokenStore
	Seen          Seen
}

type redisStorage struct {
	rdb *redis.Client
}

// NewRedisStorage accepts a possibly-nil *redis.Client. When nil, methods are no-ops.
func NewRedisStorage(rdb *redis.Client) Storage {
	rs := &redisStorage{rdb: rdb}
	return Storage{
		Users:         &UserStore{rdb: rdb},
		RefreshTokens: rs,
		Seen:          &SeenStore{rdb: rdb},
	}
}

// ---- RefreshTokenStore impl ----

func (s *redisStorage) Store(ctx context.Context, jti string, userID any, ttl time.Duration) error {
	if s.rdb == nil {
		return nil
	}
	return s.rdb.Set(ctx, "rt:"+jti, userID, ttl).Err()
}

func (s *redisStorage) IsActive(ctx context.Context, jti string) (bool, error) {
	if s.rdb == nil {

		return true, nil
	}
	n, err := s.rdb.Exists(ctx, "rt:"+jti).Result()
	return n == 1, err
}

func (s *redisStorage) Revoke(ctx context.Context, jti string) error {
	if s.rdb == nil {
		return nil
	}
	return s.rdb.Del(ctx, "rt:"+jti).Err()
}

type SeenStore struct{ 
	rdb *redis.Client 
}

func (s *SeenStore) key(userID int64) string {
	 return fmt.Sprintf("seen:%d", userID)
}

func (s *SeenStore) Add(ctx context.Context, userID, reelID int64) error {
	// Try RedisBloom BF.ADD
	if err := s.rdb.Do(ctx, "BF.ADD", s.key(userID), reelID).Err(); err == nil {
		return nil
	}
	// Fallback: standard SET
	return s.rdb.SAdd(ctx, s.key(userID), reelID).Err()
}

func (s *SeenStore) Exists(ctx context.Context, userID, reelID int64) (bool, error) {
	// Try RedisBloom BF.EXISTS
	if res := s.rdb.Do(ctx, "BF.EXISTS", s.key(userID), reelID); res.Err() == nil {
		v, err := res.Int()
		return v == 1, err
	}
	// Fallback: SISMEMBER
	n, err := s.rdb.SIsMember(ctx, s.key(userID), reelID).Result()
	return n, err
}
