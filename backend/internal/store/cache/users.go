

package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"reel-bloom/internal/store"
	"time"

	"github.com/go-redis/redis/v8"
)

type UserStore struct{ rdb *redis.Client }

func (s *UserStore) key(id int64) string { return fmt.Sprintf("user:%d", id) }

func (s *UserStore) Get(ctx context.Context, id int64) (*store.User, error) {
	if s.rdb == nil {
		return nil, nil
	}
	b, err := s.rdb.Get(ctx, s.key(id)).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var u store.User
	if err := json.Unmarshal(b, &u); err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *UserStore) Set(ctx context.Context, u *store.User) error {
	if s.rdb == nil {
		return nil
	}
	b, _ := json.Marshal(u)
	return s.rdb.Set(ctx, s.key(u.ID), b, 24*time.Hour).Err()
}

func (s *UserStore) Delete(ctx context.Context, id int64) {
	_ = s.rdb.Del(ctx, s.key(id)).Err()
}
