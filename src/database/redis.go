package database

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

var Cache *redis.Client
var CacheChannel chan string

func SetupRedis() {
	Cache = redis.NewClient(&redis.Options{
		Addr: "redis:6379",
		DB:   0,
	})

	_, err := Cache.Ping(context.Background()).Result()
	if err != nil {
		panic("❌ Redis not connected: " + err.Error())
	}
	fmt.Println("✅ Redis connected")

}

func SetupCacheChannel() {
	CacheChannel = make(chan string)

	go func (ch chan string)  {
		for {
			time.Sleep(5 * time.Second)
			key := <-ch
			Cache.Del(context.Background(), key)
			fmt.Println("Cache cleared " + key)
		}
	}(CacheChannel)
}

func ClearCache(keys ...string) {
	for _, key := range keys {
		CacheChannel <- key
	}
}
