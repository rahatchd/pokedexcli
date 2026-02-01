package pokecache

import (
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	interval := 1 * time.Second
	cache := NewCache(interval)
	entries := map[string][]byte{
		"https://example.com": []byte("data"),
		"https://example.com/path": []byte("data2"),
	}
	for key, val := range entries {
		cache.Add(key, val)
	}
	for key, val := range entries {
		cached, ok := cache.Get(key)
		if !ok {
			t.Errorf("Expected key '%s' to exist in cache", key)
			return
		}
		if string(cached) != string(val) {
			t.Errorf("Expected '%v' but found '%v' at '%s' in cache", cached, val, key)
			return
		}
	}
}

func TestReapLoop(t *testing.T) {
	interval := 1 * time.Millisecond
	cache := NewCache(interval)
	entries := map[string][]byte{
		"https://example.com": []byte("data"),
		"https://example.com/path": []byte("data2"),
	}
	for key, val := range entries {
		cache.Add(key, val)
	}
	for key := range entries {
		_, ok := cache.Get(key)
		if !ok {
			t.Errorf("Expected key '%s' to exist in cache", key)
			return
		}
	}
	time.Sleep(interval)
	for key := range entries {
		_, ok := cache.Get(key)
		if ok {
			t.Errorf("Expected key '%s' to have been reaped", key)
			return
		}
	}
}
