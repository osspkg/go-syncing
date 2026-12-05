/*
 *  Copyright (c) 2024-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package syncing

import "testing"

func TestMapOperations(t *testing.T) {
	m := NewMap[string, int](2)
	if got := m.Size(); got != 0 {
		t.Fatalf("initial size = %d, want 0", got)
	}

	m.Set("one", 1)
	m.Set("two", 2)
	m.Set("one", 10)
	if got := m.Size(); got != 2 {
		t.Fatalf("size after Set = %d, want 2", got)
	}
	if got, ok := m.Get("one"); !ok || got != 10 {
		t.Fatalf("Get(one) = %d, %t; want 10, true", got, ok)
	}
	if _, ok := m.Get("missing"); ok {
		t.Fatal("Get(missing) reported a value")
	}

	keys := make(map[string]bool)
	for _, key := range m.Keys() {
		keys[key] = true
	}
	if len(keys) != 2 || !keys["one"] || !keys["two"] {
		t.Fatalf("Keys() = %v, want one and two", keys)
	}

	if got, ok := m.Extract("one"); !ok || got != 10 {
		t.Fatalf("Extract(one) = %d, %t; want 10, true", got, ok)
	}
	if _, ok := m.Extract("one"); ok {
		t.Fatal("Extract(one) succeeded after the key was removed")
	}
	m.Del("two")
	m.Del("missing")
	if got := m.Size(); got != 0 {
		t.Fatalf("size after Del = %d, want 0", got)
	}

	m.Set("three", 3)
	m.Set("four", 4)
	m.Reset()
	if got := m.Size(); got != 0 {
		t.Fatalf("size after Reset = %d, want 0", got)
	}
}

func TestMapYield(t *testing.T) {
	m := NewMap[int, string](0)
	m.Set(1, "one")
	m.Set(2, "two")

	seen := make(map[int]string)
	for key, value := range m.Yield() {
		seen[key] = value
	}
	if len(seen) != 2 || seen[1] != "one" || seen[2] != "two" {
		t.Fatalf("Yield() = %v, want both key/value pairs", seen)
	}

	count := 0
	for range m.Yield() {
		count++
		break
	}
	if count != 1 {
		t.Fatalf("Yield() after break produced %d values, want 1", count)
	}

	seq := m.Yield()
	seq(func(key int, value string) bool {
		m.Del(key)
		return true
	})
	if m.Size() != 0 {
		t.Fatalf("map size after deleting during Yield = %d, want 0", m.Size())
	}
}
