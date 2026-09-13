package cache

import (
	"errors"
	"testing"
	"time"
)

func TestGetSet(t *testing.T) {
	c := New[string, int](time.Hour)

	if _, ok := c.Get("missing"); ok {
		t.Fatal("expected a miss on an empty cache")
	}

	c.Set("a", 1)
	v, ok := c.Get("a")
	if !ok || v != 1 {
		t.Fatalf("got (%v, %v), want (1, true)", v, ok)
	}
}

func TestExpiry(t *testing.T) {
	c := New[string, int](5 * time.Millisecond)
	c.Set("a", 1)

	if _, ok := c.Get("a"); !ok {
		t.Fatal("expected a hit immediately after Set")
	}

	time.Sleep(15 * time.Millisecond)
	if _, ok := c.Get("a"); ok {
		t.Fatal("expected a miss once the entry has expired")
	}
}

func TestGetOrLoad_CachesOnSuccess(t *testing.T) {
	c := New[string, int](time.Hour)
	calls := 0
	load := func() (int, error) {
		calls++
		return 42, nil
	}

	for range 3 {
		v, err := c.GetOrLoad("a", load)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if v != 42 {
			t.Fatalf("got %d, want 42", v)
		}
	}
	if calls != 1 {
		t.Fatalf("load called %d times, want 1 (later calls should hit the cache)", calls)
	}
}

func TestGetOrLoad_DoesNotCacheOnError(t *testing.T) {
	c := New[string, int](time.Hour)
	calls := 0
	failing := errors.New("upstream down")
	load := func() (int, error) {
		calls++
		if calls < 3 {
			return 0, failing
		}
		return 42, nil
	}

	for i := 1; i < 3; i++ {
		if _, err := c.GetOrLoad("a", load); !errors.Is(err, failing) {
			t.Fatalf("call %d: got err %v, want %v", i, err, failing)
		}
	}
	v, err := c.GetOrLoad("a", load)
	if err != nil {
		t.Fatalf("unexpected error on the call that finally succeeds: %v", err)
	}
	if v != 42 {
		t.Fatalf("got %d, want 42", v)
	}
	if calls != 3 {
		t.Fatalf("load called %d times, want 3 (a failure must not be cached)", calls)
	}
}
