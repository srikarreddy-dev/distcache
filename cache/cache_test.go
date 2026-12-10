package cache

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestLRUAndCopies(t *testing.T) {
	c, _ := New(2)
	v := []byte("x")
	c.Set("a", v, 0)
	v[0] = 'y'
	c.Set("b", []byte("b"), 0)
	got, ok := c.Get("a")
	if !ok || string(got) != "x" { t.Fatal(got) }
	got[0] = 'z'
	c.Set("c", []byte("c"), 0)
	if _, ok := c.Get("b"); ok { t.Fatal("LRU not evicted") }
	got, _ = c.Get("a")
	if string(got) != "x" { t.Fatal("mutable alias") }
	if !c.Delete("a") || c.Delete("a") { t.Fatal("delete") }
}

func TestTTL(t *testing.T) {
	now := time.Unix(0, 0)
	c, _ := newWithClock(2, func() time.Time { return now })
	c.Set("x", nil, time.Second)
	now = now.Add(time.Second)
	if _, ok := c.Get("x"); ok { t.Fatal("expired value") }
	if c.Set("x", nil, -1) == nil { t.Fatal("negative ttl") }
	if _, err := New(0); err == nil { t.Fatal("capacity") }
}

func TestPurgeExpiredAndStats(t *testing.T) {
	now := time.Unix(0, 0)
	c, _ := newWithClock(3, func() time.Time { return now })
	c.Set("expired-a", []byte("a"), time.Second)
	c.Set("permanent", []byte("p"), 0)
	c.Set("expired-b", []byte("b"), 2*time.Second)
	now = now.Add(2 * time.Second)
	if got := c.Stats(); got.Items != 3 || got.Capacity != 3 { t.Fatalf("stats before purge: %+v", got) }
	if removed := c.PurgeExpired(); removed != 2 { t.Fatalf("removed %d", removed) }
	if got := c.Stats(); got.Items != 1 || got.Capacity != 3 { t.Fatalf("stats after purge: %+v", got) }
}

func TestBackgroundSweeperAndIdempotentClose(t *testing.T) {
	c, err := NewWithOptions(4, 5*time.Millisecond)
	if err != nil { t.Fatal(err) }
	if err := c.Set("short", []byte("value"), 15*time.Millisecond); err != nil { t.Fatal(err) }
	deadline := time.Now().Add(time.Second)
	for c.Stats().Items != 0 && time.Now().Before(deadline) { time.Sleep(5*time.Millisecond) }
	if c.Stats().Items != 0 { t.Fatal("background sweeper did not remove expired entry") }
	c.Close()
	c.Close()
	if err := c.Set("after-close", []byte("still usable"), 0); err != nil { t.Fatal(err) }
	if _, ok := c.Get("after-close"); !ok { t.Fatal("Close should stop cleanup only") }
	if _, err := NewWithOptions(1, -time.Second); err == nil { t.Fatal("negative cleanup interval") }
}

func TestConcurrent(t *testing.T) {
	c, _ := New(100)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				k := fmt.Sprintf("%d-%d", i, j)
				c.Set(k, []byte(k), 0)
				if v, ok := c.Get(k); ok && string(v) != k { t.Error("wrong value") }
			}
		}(i)
	}
	wg.Wait()
	if c.Stats().Items > 100 { t.Fatal("capacity exceeded") }
}

func BenchmarkSetGet(b *testing.B) {
	c, _ := New(1024)
	value := []byte("benchmark-value")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("key-%d", i%1024)
		_ = c.Set(key, value, 0)
		_, _ = c.Get(key)
	}
}
