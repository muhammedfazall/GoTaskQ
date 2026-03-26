package broker

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/redis/go-redis/v9"
)

const queueKey = "gotaskq:jobs"

type JobMessage struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Priority int    `json:"priority"`
}

type Broker struct {
	client *redis.Client
}

func New(addr string) *Broker {
	client := redis.NewClient(&redis.Options{
		Addr: addr,
	})
	return &Broker{client: client}
}

func (b *Broker) Ping(ctx context.Context) error {
	return b.client.Ping(ctx).Err()
}

func (b *Broker) Push(ctx context.Context, msg JobMessage) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("broker: marshal job: %w", err)
	}

	return b.client.ZAdd(ctx, queueKey, redis.Z{
		Score:  float64(-msg.Priority),
		Member: string(data),
	}).Err()
}

func (b *Broker) Pop(ctx context.Context) (*JobMessage, error) {
	results, err := b.client.ZPopMin(ctx, queueKey, 1).Result()
	if err != nil {
		return nil, fmt.Errorf("broker: pop job: %w", err)
	}
	if len(results) == 0 {
		return nil, nil
	}

	var msg JobMessage
	if err := json.Unmarshal([]byte(results[0].Member.(string)), &msg); err != nil {
		return nil, fmt.Errorf("broker: unmarshal job: %w", err)
	}
	return &msg, nil
}

func (b *Broker) Len(ctx context.Context) (int64,error) {
	return b.client.ZCard(ctx, queueKey).Result()
}
