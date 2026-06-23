package flags

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"time"

	"github.com/redis/go-redis/v9"
)

const redisKey = "flags:all"

// Variant is one arm of an A/B experiment.
type Variant struct {
	Key    string  `json:"key"`
	Weight float64 `json:"weight"`
}

// Flag represents a feature flag or experiment.
type Flag struct {
	Key      string    `json:"key"`
	Enabled  bool      `json:"enabled"`
	Variants []Variant `json:"variants,omitempty"`
	Updated  time.Time `json:"updated"`
}

// Store persists flags in Redis.
type Store struct {
	rdb *redis.Client
}

func NewStore(rdb *redis.Client) *Store {
	return &Store{rdb: rdb}
}

func (s *Store) List(ctx context.Context) ([]Flag, error) {
	raw, err := s.rdb.Get(ctx, redisKey).Bytes()
	if err == redis.Nil {
		return []Flag{}, nil
	}
	if err != nil {
		return nil, err
	}
	var flags []Flag
	if err := json.Unmarshal(raw, &flags); err != nil {
		return nil, err
	}
	return flags, nil
}

func (s *Store) Upsert(ctx context.Context, flag Flag) (Flag, error) {
	flags, err := s.List(ctx)
	if err != nil {
		return Flag{}, err
	}
	flag.Updated = time.Now().UTC()
	found := false
	for i, f := range flags {
		if f.Key == flag.Key {
			flags[i] = flag
			found = true
			break
		}
	}
	if !found {
		flags = append(flags, flag)
	}
	data, err := json.Marshal(flags)
	if err != nil {
		return Flag{}, err
	}
	if err := s.rdb.Set(ctx, redisKey, data, 0).Err(); err != nil {
		return Flag{}, err
	}
	return flag, nil
}

// Evaluate returns whether a flag is on for a user, and which variant bucket they land in.
func Evaluate(flag Flag, userID string) (enabled bool, variant string) {
	if !flag.Enabled {
		return false, ""
	}
	if len(flag.Variants) == 0 {
		return true, "control"
	}
	bucket := hashBucket(userID + ":" + flag.Key)
	cumulative := 0.0
	for _, v := range flag.Variants {
		cumulative += v.Weight
		if bucket < cumulative {
			return true, v.Key
		}
	}
	return true, flag.Variants[len(flag.Variants)-1].Key
}

func hashBucket(input string) float64 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(input))
	return float64(h.Sum32()%10000) / 10000.0
}

func Validate(flag Flag) error {
	if flag.Key == "" {
		return fmt.Errorf("flag key is required")
	}
	total := 0.0
	for _, v := range flag.Variants {
		if v.Weight < 0 {
			return fmt.Errorf("variant weight cannot be negative")
		}
		total += v.Weight
	}
	if len(flag.Variants) > 0 && total > 1.0001 {
		return fmt.Errorf("variant weights must sum to <= 1, got %.2f", total)
	}
	return nil
}
