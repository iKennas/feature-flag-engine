package pubsub

import (
	"context"
	"encoding/json"

	"github.com/redis/go-redis/v9"
)

const Channel = "flag_updates"

// Broadcaster publishes flag change events over Redis Pub/Sub.
type Broadcaster struct {
	rdb *redis.Client
}

func New(rdb *redis.Client) *Broadcaster {
	return &Broadcaster{rdb: rdb}
}

func (b *Broadcaster) Publish(ctx context.Context, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return b.rdb.Publish(ctx, Channel, data).Err()
}

func (b *Broadcaster) Subscribe(ctx context.Context) *redis.PubSub {
	return b.rdb.Subscribe(ctx, Channel)
}
