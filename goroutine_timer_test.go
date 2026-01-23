package gotutorial

import (
	"fmt"
	"sync"
	"time"
)

// Example 1: Simple Timer - One-time delay
func simpleTimer() {
	fmt.Println("=== Simple Timer Example ===")

	fmt.Println("Starting timer for 2 seconds...")
	timer := time.NewTimer(2 * time.Second)

	// Block until timer fires
	<-timer.C
	fmt.Println("Timer fired!")
}

// Example 2: Timer with time.After - Cleaner syntax
func timeAfterExample() {
	fmt.Println("\n=== time.After Example ===")

	fmt.Println("Waiting 1 second...")
	<-time.After(1 * time.Second)
	fmt.Println("Done!")
}

// Example 3: Cancellable Timer
func cancellableTimer() {
	fmt.Println("\n=== Cancellable Timer Example ===")

	timer := time.NewTimer(5 * time.Second)

	go func() {
		<-timer.C
		fmt.Println("Timer fired (this won't print)")
	}()

	time.Sleep(500 * time.Millisecond)
	stopped := timer.Stop()

	if stopped {
		fmt.Println("Timer stopped before firing")
	} else {
		fmt.Println("Timer already fired")
	}
}

// Example 4: Request Timeout Pattern
func requestWithTimeout() {
	fmt.Println("\n=== Request Timeout Example ===")

	result := make(chan string, 1)

	// Simulate slow API call
	go func() {
		time.Sleep(3 * time.Second)
		result <- "API response"
	}()

	// Wait for result or timeout
	select {
	case res := <-result:
		fmt.Println("Received:", res)
	case <-time.After(1 * time.Second):
		fmt.Println("Request timeout!")
	}
}

// Example 5: Ticker - Periodic Events
func tickerExample() {
	fmt.Println("\n=== Ticker Example ===")

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	count := 0
	for t := range ticker.C {
		count++
		fmt.Printf("Tick %d at %s\n", count, t.Format("15:04:05"))
		if count >= 3 {
			return
		}
	}
}

// Example 6: Heartbeat Monitor (Production Pattern)
type HeartbeatMonitor struct {
	mu            sync.Mutex
	lastHeartbeat time.Time
	timeout       time.Duration
	onTimeout     func()
}

func NewHeartbeatMonitor(timeout time.Duration, onTimeout func()) *HeartbeatMonitor {
	return &HeartbeatMonitor{
		lastHeartbeat: time.Now(),
		timeout:       timeout,
		onTimeout:     onTimeout,
	}
}

func (h *HeartbeatMonitor) Start() {
	ticker := time.NewTicker(h.timeout / 2)
	defer ticker.Stop()

	for range ticker.C {
		h.mu.Lock()
		elapsed := time.Since(h.lastHeartbeat)
		h.mu.Unlock()

		if elapsed > h.timeout {
			fmt.Println("Heartbeat timeout detected!")
			if h.onTimeout != nil {
				h.onTimeout()
			}
			return
		}
	}
}

func (h *HeartbeatMonitor) RecordHeartbeat() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.lastHeartbeat = time.Now()
	fmt.Println("Heartbeat received")
}

// Example 7: Rate Limiter
type RateLimiter struct {
	ticker *time.Ticker
	tokens chan struct{}
}

func NewRateLimiter(requestsPerSecond int) *RateLimiter {
	rl := &RateLimiter{
		ticker: time.NewTicker(time.Second / time.Duration(requestsPerSecond)),
		tokens: make(chan struct{}, requestsPerSecond),
	}

	// Fill token bucket
	for i := 0; i < requestsPerSecond; i++ {
		rl.tokens <- struct{}{}
	}

	// Refill tokens
	go func() {
		for range rl.ticker.C {
			select {
			case rl.tokens <- struct{}{}:
			default:
				// Bucket full
			}
		}
	}()

	return rl
}

func (rl *RateLimiter) Wait() {
	<-rl.tokens
}

func (rl *RateLimiter) Stop() {
	rl.ticker.Stop()
}

// Example 8: Retry with Exponential Backoff
func retryWithBackoff() {
	fmt.Println("\n=== Retry with Backoff Example ===")

	maxRetries := 4
	baseDelay := 100 * time.Millisecond

	for attempt := 0; attempt < maxRetries; attempt++ {
		fmt.Printf("Attempt %d...\n", attempt+1)

		// Simulate operation
		if attempt == 2 {
			fmt.Println("Success!")
			return
		}

		// Exponential backoff: 100ms, 200ms, 400ms, 800ms
		delay := baseDelay * (1 << attempt)
		fmt.Printf("Failed, retrying in %v\n", delay)
		time.Sleep(delay)
	}

	fmt.Println("Max retries reached")
}

// Example 9: Debounce Function
type Debouncer struct {
	mu    sync.Mutex
	timer *time.Timer
	delay time.Duration
}

func NewDebouncer(delay time.Duration) *Debouncer {
	return &Debouncer{
		delay: delay,
	}
}

func (d *Debouncer) Debounce(fn func()) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.timer != nil {
		d.timer.Stop()
	}

	d.timer = time.AfterFunc(d.delay, fn)
}

// Example 10: Cache with TTL
type CacheItem struct {
	value     interface{}
	expiresAt time.Time
}

type TTLCache struct {
	mu    sync.RWMutex
	items map[string]*CacheItem
}

func NewTTLCache() *TTLCache {
	cache := &TTLCache{
		items: make(map[string]*CacheItem),
	}

	// Cleanup expired items every 30 seconds
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			cache.cleanup()
		}
	}()

	return cache
}

func (c *TTLCache) Set(key string, value interface{}, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items[key] = &CacheItem{
		value:     value,
		expiresAt: time.Now().Add(ttl),
	}
}

func (c *TTLCache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, exists := c.items[key]
	if !exists || time.Now().After(item.expiresAt) {
		return nil, false
	}

	return item.value, true
}

func (c *TTLCache) cleanup() {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	for key, item := range c.items {
		if now.After(item.expiresAt) {
			delete(c.items, key)
		}
	}
}

func TestTimerComplex() {
	// Run examples
	simpleTimer()
	timeAfterExample()
	cancellableTimer()
	requestWithTimeout()
	tickerExample()

	// Heartbeat monitor
	fmt.Println("\n=== Heartbeat Monitor Example ===")
	monitor := NewHeartbeatMonitor(2*time.Second, func() {
		fmt.Println("Connection lost!")
	})

	go monitor.Start()

	// Simulate heartbeats
	for i := 0; i < 3; i++ {
		time.Sleep(800 * time.Millisecond)
		monitor.RecordHeartbeat()
	}
	time.Sleep(3 * time.Second) // Wait for timeout

	// Rate limiter
	fmt.Println("\n=== Rate Limiter Example ===")
	limiter := NewRateLimiter(2) // 2 requests per second
	defer limiter.Stop()

	for i := 0; i < 5; i++ {
		limiter.Wait()
		fmt.Printf("Request %d sent at %s\n", i+1, time.Now().Format("15:04:05.000"))
	}

	retryWithBackoff()

	// Debouncer
	fmt.Println("\n=== Debouncer Example ===")
	debouncer := NewDebouncer(300 * time.Millisecond)

	for i := 0; i < 5; i++ {
		debouncer.Debounce(func() {
			fmt.Println("Debounced function executed!")
		})
		time.Sleep(100 * time.Millisecond)
	}
	time.Sleep(500 * time.Millisecond) // Wait for debounced execution

	// TTL Cache
	fmt.Println("\n=== TTL Cache Example ===")
	cache := NewTTLCache()
	cache.Set("session", "user123", 2*time.Second)

	if val, ok := cache.Get("session"); ok {
		fmt.Printf("Found: %v\n", val)
	}

	time.Sleep(3 * time.Second)

	if _, ok := cache.Get("session"); !ok {
		fmt.Println("Session expired")
	}

	fmt.Println("\nAll examples completed!")
}
