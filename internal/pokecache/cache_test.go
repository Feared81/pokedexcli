package pokecache

import (
	"bytes"
	"testing"
	"time"
)

func TestCacheAddGet(t *testing.T) {
	cache := NewCache(time.Minute)

	cache.Add("first", []byte("hello"))
	cache.Add("second", []byte("world"))

	// Check both after adding them to the same cache.
	expected := map[string][]byte{
		"first":  []byte("hello"),
		"second": []byte("world"),
	}

	for key, want := range expected {
		got, ok := cache.Get(key)
		if !ok {
			t.Errorf("key %q was not found", key)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("key %q: got %q, want %q", key, got, want)
		}
	}
}

func TestCacheMissingKey(t *testing.T) {
	cache := NewCache(time.Minute)
	cache.Add("existing", []byte("hello"))

	got, ok := cache.Get("missing")

	if ok {
		t.Error("expected false for a missing key")
	}

	if got != nil {
		t.Errorf("expected nil for a missing key, got %q", got)
	}
}

func TestCacheReplace(t *testing.T) {
	cache := NewCache(time.Minute)

	cache.Add("first", []byte("original"))
	cache.Add("second", []byte("unchanged"))
	cache.Add("first", []byte("replacement"))

	expected := map[string][]byte{
		"first":  []byte("replacement"),
		"second": []byte("unchanged"),
	}

	for key, want := range expected {
		got, ok := cache.Get(key)
		if !ok {
			t.Errorf("key %q was not found", key)
			continue
		}

		if !bytes.Equal(got, want) {
			t.Errorf("key %q: got %q, want %q", key, got, want)
		}
	}
}

func TestCacheReapKeepsFreshEntry(t *testing.T) {
	interval := time.Minute
	cache := NewCache(interval)
	want := []byte("hello")

	cache.Add("first", want)
	cache.reap(time.Now(), interval)

	got, ok := cache.Get("first")
	if !ok {
		t.Fatal("fresh entry was removed")
	}

	if !bytes.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCacheEventuallyRemovesOldEntry(t *testing.T) {
	cache := NewCache(20 * time.Millisecond)
	cache.Add("first", []byte("hello"))

	deadline := time.Now().Add(2 * time.Second)

	for time.Now().Before(deadline) {
		got, ok := cache.Get("first")
		if !ok {
			if got != nil {
				t.Errorf("missing entry returned %q, want nil", got)
			}
			return
		}
		time.Sleep(5 * time.Millisecond)
	}

	t.Fatal("old entry was not removed before the deadline")
}
