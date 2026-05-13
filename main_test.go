package main

import (
	"sync"
	"testing"
	"time"
)

func TestConcurrentPut(t *testing.T) {
	cache := NewCache()

	var wg sync.WaitGroup

	for range 10 {
		wg.Add(1)

		go func() {
			defer wg.Done()
			cache.Put("api.example.com", []string{"10.0.0.1"}, 30*time.Second)
		}()
	}

	wg.Wait()

	r, ok := cache.Lookup("api.example.com")
	if !ok {
		t.Fatal("expected cached record")
	}

	if r.Name != "api.example.com" {
		t.Errorf("expected api.example.com, got %s", r.Name)
	}
}

func TestConcurrentResolve(t *testing.T) {
	cache := NewCache()

	domains := []string{
		"api.example.com",
		"cdn.example.com",
		"db.example.com",
		"auth.example.com",
		"cache.example.com",
	}

	records := cache.Resolve(domains)
	if len(records) != len(domains) {
		t.Errorf("expected %d records, got %d", len(domains), len(records))
	}
}

func TestConcurrentLookup(t *testing.T) {
	cache := NewCache()
	cache.Put("db.example.com", []string{"10.0.2.1"}, 30*time.Second)

	var wg sync.WaitGroup

	for range 20 {
		wg.Add(1)

		go func() {
			defer wg.Done()
			cache.Lookup("db.example.com")
		}()

		wg.Add(1)

		go func() {
			defer wg.Done()
			cache.Put("db.example.com", []string{"10.0.2.2"}, 30*time.Second)
		}()
	}

	wg.Wait()
}

func TestConcurrentExpiry(t *testing.T) {
	cache := NewCache()
	cache.Put("api.example.com", []string{"10.0.0.1"}, 5*time.Millisecond)

	time.Sleep(10 * time.Millisecond)

	var wg sync.WaitGroup

	for range 20 {
		wg.Add(1)

		go func() {
			defer wg.Done()

			if _, ok := cache.Lookup("api.example.com"); ok {
				t.Error("expected record to be expired")
			}
		}()
	}

	wg.Wait()
}
