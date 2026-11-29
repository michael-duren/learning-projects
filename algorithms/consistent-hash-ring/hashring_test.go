package hashring

import "testing"

func TestHashRing(t *testing.T) {
	hashes := map[string]uint64{
		"A:0": 20, "B:0": 50, "C:0": 80, "D:0": 40,
		"key1": 10, "key2": 35, "key3": 65, "key4": 90, "key5": 50,
	}
	ring := Constructor(1, func(s string) uint64 { return hashes[s] })
	check := func(key, want string) {
		t.Helper()
		if got := ring.Get(key); got != want {
			t.Errorf("Get(%q) = %q; want %q", key, got, want)
		}
	}
	check("key1", "")
	ring.Add("A")
	ring.Add("B")
	ring.Add("C")
	check("key1", "A")
	check("key2", "B")
	check("key3", "C")
	check("key4", "A")
	check("key5", "B")
	ring.Add("D")
	check("key1", "A")
	check("key2", "D")
	check("key3", "C")
	check("key4", "A")
	check("key5", "B")
	ring.Add("D")
	check("key2", "D")
	ring.Remove("D")
	check("key2", "B")
	ring.Remove("B")
	check("key2", "C")
	check("key5", "C")
	ring.Remove("X")
	check("key1", "A")
	ring.Remove("C")
	for _, key := range []string{"key1", "key2", "key3", "key4", "key5"} {
		check(key, "A")
	}
	ring.Remove("A")
	check("key1", "")
}

func TestVirtualNodes(t *testing.T) {
	hashes := map[string]uint64{
		"A:0": 10, "A:1": 70, "B:0": 30, "B:1": 90,
		"key1": 5, "key2": 25, "key3": 60, "key4": 85, "key5": 95,
	}
	ring := Constructor(2, func(s string) uint64 { return hashes[s] })
	ring.Add("A")
	ring.Add("B")
	expected := map[string]string{"key1": "A", "key2": "B", "key3": "A", "key4": "B", "key5": "A"}
	for key, want := range expected {
		if got := ring.Get(key); got != want {
			t.Errorf("Get(%q) = %q; want %q", key, got, want)
		}
	}
	ring.Remove("A")
	for key := range expected {
		if got := ring.Get(key); got != "B" {
			t.Errorf("Get(%q) = %q; want B", key, got)
		}
	}
	ring.Add("A")
	for key, want := range expected {
		if got := ring.Get(key); got != want {
			t.Errorf("After re-add: Get(%q) = %q; want %q", key, got, want)
		}
	}
}

func TestHashSpaceBoundaries(t *testing.T) {
	const max = ^uint64(0)
	hashes := map[string]uint64{"A:0": 0, "B:0": max, "zero": 0, "one": 1, "max": max, "nearMax": max - 1}
	ring := Constructor(1, func(s string) uint64 { return hashes[s] })
	ring.Add("B")
	ring.Add("A")
	for key, want := range map[string]string{"zero": "A", "one": "B", "max": "B", "nearMax": "B"} {
		if got := ring.Get(key); got != want {
			t.Errorf("Get(%q) = %q; want %q", key, got, want)
		}
	}
	ring.Remove("B")
	if got := ring.Get("max"); got != "A" {
		t.Errorf("Get(max) = %q; want A", got)
	}
}
