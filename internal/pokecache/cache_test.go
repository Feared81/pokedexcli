package pokecache

import (
	"bytes"
	"testing"
)

func TestCacheAddGet(t *testing.T) {
	cache := NewCache()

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
	cache := NewCache()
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
	cache := NewCache()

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
