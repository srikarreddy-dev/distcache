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
	if !ok || string(got) != "x" {
		t.Fatal(got)
	}
	got[0] = 'z'
	c.Set("c", []byte("c"), 0)
	if _, ok := c.Get("b"); ok {
		t.Fatal("LRU not evicted")
	}
	got, _ = c.Get("a")
	if string(got) != "x" {
		t.Fatal("mutable alias")
	}
	if !c.Delete("a") || c.Delete("a") {
		t.Fatal("delete")
	}
}
func TestTTL(t *testing.T) {
	now := time.Unix(0, 0)
	c, _ := newWithClock(2, func() time.Time { return now })
	c.Set("x", nil, time.Second)
	now = now.Add(time.Second)
	if _, ok := c.Get("x"); ok {
		t.Fatal("expired value")
	}
	if c.Set("x", nil, -1) == nil {
		t.Fatal("negative ttl")
	}
	if _, err := New(0); err == nil {
		t.Fatal("capacity")
	}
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
				if v, ok := c.Get(k); ok && string(v) != k {
					t.Error("wrong value")
				}
			}
		}(i)
	}
	wg.Wait()
	if len(c.items) > 100 {
		t.Fatal("capacity exceeded")
	}
}
