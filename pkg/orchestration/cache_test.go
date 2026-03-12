package orchestration

import (
	"sync"
	"testing"
	"time"
)

// TestCacheBasicOperations tests basic Get/Set operations
func TestCacheBasicOperations(t *testing.T) {
	cache := NewCache()

	// Test Set and Get
	cache.Set("key1", "value1")
	value, exists := cache.Get("key1")
	if !exists {
		t.Error("Expected key1 to exist")
	}
	if value != "value1" {
		t.Errorf("Expected value1, got %v", value)
	}

	// Test non-existent key
	_, exists = cache.Get("nonexistent")
	if exists {
		t.Error("Expected nonexistent key to not exist")
	}
}

// TestCacheOverwrite tests that Set overwrites existing entries
func TestCacheOverwrite(t *testing.T) {
	cache := NewCache()

	cache.Set("key1", "value1")
	cache.Set("key1", "value2")

	value, exists := cache.Get("key1")
	if !exists {
		t.Error("Expected key1 to exist")
	}
	if value != "value2" {
		t.Errorf("Expected value2 after overwrite, got %v", value)
	}
}

// TestCacheTimestamp tests that timestamps are updated correctly
func TestCacheTimestamp(t *testing.T) {
	cache := NewCache()

	before := time.Now()
	cache.Set("key1", "value1")
	after := time.Now()

	cache.mu.RLock()
	entry := cache.entries["key1"]
	cache.mu.RUnlock()

	if entry.Timestamp.Before(before) || entry.Timestamp.After(after) {
		t.Error("Timestamp not within expected range")
	}
}

// TestCacheConcurrency tests thread-safety with concurrent reads and writes
func TestCacheConcurrency(t *testing.T) {
	cache := NewCache()
	const numGoroutines = 100
	const numOperations = 100

	var wg sync.WaitGroup
	wg.Add(numGoroutines * 2) // readers + writers

	// Writers
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < numOperations; j++ {
				key := string(rune('a' + (id % 26)))
				cache.Set(key, id*numOperations+j)
			}
		}(i)
	}

	// Readers
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < numOperations; j++ {
				key := string(rune('a' + (id % 26)))
				cache.Get(key)
			}
		}(i)
	}

	wg.Wait()
	// If we reach here without deadlock or race conditions, the test passes
}

// TestCacheMultipleTypes tests caching different value types
func TestCacheMultipleTypes(t *testing.T) {
	cache := NewCache()

	// String
	cache.Set("string", "hello")
	// Int
	cache.Set("int", 42)
	// Struct
	type testStruct struct {
		Name string
		Age  int
	}
	cache.Set("struct", testStruct{Name: "Alice", Age: 30})
	// Slice
	cache.Set("slice", []int{1, 2, 3})

	// Verify all types
	if v, ok := cache.Get("string"); !ok || v.(string) != "hello" {
		t.Error("String value mismatch")
	}
	if v, ok := cache.Get("int"); !ok || v.(int) != 42 {
		t.Error("Int value mismatch")
	}
	if v, ok := cache.Get("struct"); !ok {
		t.Error("Struct not found")
	} else if s := v.(testStruct); s.Name != "Alice" || s.Age != 30 {
		t.Error("Struct value mismatch")
	}
	if v, ok := cache.Get("slice"); !ok {
		t.Error("Slice not found")
	} else if len(v.([]int)) != 3 {
		t.Error("Slice length mismatch")
	}
}

// TestCacheIsolation tests that multiple cache instances are independent
func TestCacheIsolation(t *testing.T) {
	cache1 := NewCache()
	cache2 := NewCache()

	cache1.Set("key", "value1")
	cache2.Set("key", "value2")

	v1, _ := cache1.Get("key")
	v2, _ := cache2.Get("key")

	if v1 == v2 {
		t.Error("Cache instances should be isolated")
	}
	if v1 != "value1" || v2 != "value2" {
		t.Error("Cache values don't match expected")
	}
}

// TestCacheEmpty tests operations on empty cache
func TestCacheEmpty(t *testing.T) {
	cache := NewCache()

	_, exists := cache.Get("any_key")
	if exists {
		t.Error("Empty cache should not contain any keys")
	}
}

// BenchmarkCacheSet benchmarks Set operations
func BenchmarkCacheSet(b *testing.B) {
	cache := NewCache()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cache.Set("key", i)
	}
}

// BenchmarkCacheGet benchmarks Get operations
func BenchmarkCacheGet(b *testing.B) {
	cache := NewCache()
	cache.Set("key", "value")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cache.Get("key")
	}
}

// BenchmarkCacheConcurrentAccess benchmarks concurrent access patterns
func BenchmarkCacheConcurrentAccess(b *testing.B) {
	cache := NewCache()
	cache.Set("key", "value")

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if b.N%2 == 0 {
				cache.Get("key")
			} else {
				cache.Set("key", b.N)
			}
		}
	})
}
