package main

import (
	"fmt"
	"time"
)

/*
In backend systems, we cache data to avoid hitting the database repeatedly.
But the caching strategy can change — sometimes Redis, sometimes in-memory.
So we define a Cache interface that any implementation must satisfy.
*/
type Cache interface {
	Get(key string) (string, bool)
	Set(key string, value string, ttl time.Duration)
}

/*
InMemoryCache is a simple map-based cache.
Used in development or testing — no external dependency.
*/
type InMemoryCache struct {
	store map[string]string
}

func (c *InMemoryCache) Get(key string) (string, bool) {
	val, ok := c.store[key]
	return val, ok
}

func (c *InMemoryCache) Set(key string, value string, ttl time.Duration) {
	// TTL ignored in in-memory — just store it
	c.store[key] = value
}

/*
RedisCache would talk to real Redis in production.
Same interface — caller doesn't change at all.
*/
type RedisCache struct {
	addr string
}

func (r *RedisCache) Get(key string) (string, bool) {
	// TODO: real Redis GET via go-redis
	fmt.Printf("[Redis] GET %s\n", key)
	return "", false
}

func (r *RedisCache) Set(key string, value string, ttl time.Duration) {
	// TODO: real Redis SET with EX via go-redis
	fmt.Printf("[Redis] SET %s=%s ttl=%s\n", key, value, ttl)
}

/*
GetUserProfile uses Cache interface — doesn't know if it's Redis or memory.
This is the real power: swap cache layer without touching business logic.
*/
func GetUserProfile(cache Cache, userID string) string {
	key := "user:" + userID

	if val, ok := cache.Get(key); ok {
		fmt.Println("cache hit")
		return val
	}

	// cache miss — fetch from DB (simulated)
	profile := "profile_data_for_" + userID
	cache.Set(key, profile, 5*time.Minute)
	return profile
}

func main() {
	// dev: use in-memory
	cache := &InMemoryCache{store: make(map[string]string)}

	fmt.Println(GetUserProfile(cache, "user-123")) // miss — fetches, stores
	fmt.Println(GetUserProfile(cache, "user-123")) // hit — returns from cache

	// prod: swap to Redis, GetUserProfile stays exactly the same
	// cache := &RedisCache{addr: "localhost:6379"}
}
