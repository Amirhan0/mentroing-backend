package redis

import "github.com/Amirhan0/mentoring-backend/internal/infrastructure/redis"

type Redis struct {
	client *redis.Client
}

func New(client *redis.Client) *Redis {
	return &Redis{client: client}
}
