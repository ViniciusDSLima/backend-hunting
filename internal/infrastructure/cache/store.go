package cache

import (
	"context"
	"encoding/json"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type Store struct {
	rdb *redis.Client
	ttl time.Duration
}

func NewStore(redisURL string, ttl time.Duration) (*Store, error) {
	if redisURL == "" {
		return &Store{nil, ttl}, nil
	}
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, err
	}
	return &Store{rdb: redis.NewClient(opt), ttl: ttl}, nil
}

func (s *Store) Enabled() bool {
	return s != nil && s.rdb != nil
}

func (s *Store) GetData(ctx context.Context, key string) (gin.H, bool) {
	if !s.Enabled() {
		return nil, false
	}
	val, err := s.rdb.Get(ctx, key).Bytes()
	if err != nil {
		return nil, false
	}
	var m map[string]interface{}
	if err := json.Unmarshal(val, &m); err != nil {
		return nil, false
	}
	return gin.H(m), true
}

func (s *Store) SetData(ctx context.Context, key string, data gin.H) error {
	if !s.Enabled() {
		return nil
	}
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return s.rdb.Set(ctx, key, b, s.ttl).Err()
}

func (s *Store) Delete(ctx context.Context, keys ...string) {
	if !s.Enabled() || len(keys) == 0 {
		return
	}
	s.rdb.Del(ctx, keys...)
}

func (s *Store) DeletePrefix(ctx context.Context, prefix string) error {
	if !s.Enabled() {
		return nil
	}
	var cursor uint64
	for {
		keys, next, err := s.rdb.Scan(ctx, cursor, prefix+"*", 100).Result()
		if err != nil {
			return err
		}
		if len(keys) > 0 {
			s.rdb.Del(ctx, keys...)
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}
	return nil
}

func (s *Store) InvalidateJob(ctx context.Context, jobID, recruiterID string) {
	if !s.Enabled() {
		return
	}
	_ = s.DeletePrefix(ctx, JobsSearchCachePrefix())
	s.Delete(ctx, JobByIDCacheKey(jobID), MeJobsCacheKey(recruiterID), JobApplicationsCacheKey(jobID))
}

func (s *Store) InvalidateCandidateApplications(ctx context.Context, candidateID string) {
	if !s.Enabled() {
		return
	}
	s.Delete(ctx, MeApplicationsCacheKey(candidateID))
}
