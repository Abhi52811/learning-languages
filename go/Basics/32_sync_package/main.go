package main

import (
	"fmt"
	"sync"
)

// Counter protects n with a Mutex so goroutines can increment it safely.
type Counter struct {
	mu sync.Mutex
	n  int
}

func (c *Counter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
}

func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

// Cache uses RWMutex: many readers can hold RLock at once, writers take Lock.
type Cache struct {
	mu   sync.RWMutex
	data map[string]string
}

func (c *Cache) Get(key string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.data[key]
	return v, ok
}

func (c *Cache) Set(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = value
}

var (
	once   sync.Once
	config map[string]string
)

// loadConfig is safe to call from many goroutines; the body runs only once.
func loadConfig() map[string]string {
	once.Do(func() {
		fmt.Println("loading config (runs once)")
		config = map[string]string{"env": "dev"}
	})
	return config
}

func main() {
	// 1. WaitGroup waits for all goroutines; Mutex protects the shared counter.
	var counter Counter
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter.Inc()
		}()
	}
	wg.Wait()
	fmt.Println("counter:", counter.Value())

	// 2. RWMutex on a map written by several goroutines.
	cache := &Cache{data: map[string]string{}}
	var cacheWG sync.WaitGroup
	for i := 0; i < 5; i++ {
		cacheWG.Add(1)
		go func(n int) {
			defer cacheWG.Done()
			cache.Set(fmt.Sprintf("k%d", n), fmt.Sprintf("v%d", n))
		}(i)
	}
	cacheWG.Wait()
	v, ok := cache.Get("k3")
	fmt.Println("k3 ->", v, ok)

	// 3. Once: three calls, but the setup prints only once.
	for i := 0; i < 3; i++ {
		fmt.Println("env:", loadConfig()["env"])
	}
}
