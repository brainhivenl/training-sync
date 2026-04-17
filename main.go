package main

import (
	"fmt"
	"sync"
	"time"
)

type Record struct {
	mu        sync.RWMutex
	Name      string
	Addresses []string
	TTL       time.Duration
	CachedAt  time.Time
}

func (r Record) Expired() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return time.Since(r.CachedAt) > r.TTL
}

type Cache struct {
	entries map[string]*Record
}

func NewCache() *Cache {
	return &Cache{
		entries: make(map[string]*Record),
	}
}

func (c *Cache) Put(name string, addrs []string, ttl time.Duration) {
	c.entries[name] = &Record{
		Name:      name,
		Addresses: addrs,
		TTL:       ttl,
		CachedAt:  time.Now(),
	}
}

func (c *Cache) Lookup(name string) (Record, bool) {
	r, ok := c.entries[name]
	if !ok {
		return Record{}, false
	}

	if r.Expired() {
		delete(c.entries, name)
		return Record{}, false
	}

	return *r, true
}

func (c *Cache) Resolve(domains []string) []Record {
	var results []Record

	for _, domain := range domains {
		go func() {
			addrs := fakeLookup(domain)
			c.Put(domain, addrs, 30*time.Second)
		}()
	}

	time.Sleep(15 * time.Millisecond)

	for _, domain := range domains {
		if r, ok := c.Lookup(domain); ok {
			results = append(results, r)
		}
	}

	return results
}

func fakeLookup(domain string) []string {
	time.Sleep(time.Duration(len(domain)) * time.Millisecond)

	switch domain {
	case "api.example.com":
		return []string{"10.0.0.1", "10.0.0.2"}
	case "cdn.example.com":
		return []string{"10.0.1.1"}
	case "db.example.com":
		return []string{"10.0.2.1", "10.0.2.2", "10.0.2.3"}
	case "auth.example.com":
		return []string{"10.0.3.1"}
	case "cache.example.com":
		return []string{"10.0.4.1", "10.0.4.2"}
	default:
		return []string{"127.0.0.1"}
	}
}

func main() {
	cache := NewCache()

	domains := []string{
		"api.example.com",
		"cdn.example.com",
		"db.example.com",
		"auth.example.com",
		"cache.example.com",
	}

	records := cache.Resolve(domains)

	fmt.Printf("Resolved %d/%d domains:\n\n", len(records), len(domains))

	for _, r := range records {
		fmt.Printf("  %-20s -> %v\n", r.Name, r.Addresses)
	}
}
