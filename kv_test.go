package main

import (
	"bytes"
	"path/filepath"
	"testing"
)

// TestEncodingDecode checks that an entry survives a round trip through bytes
func TestEncodingDecode(test *testing.T) {
	in := Entry{key: []byte("name"), val: []byte("Jssa")}
	var out Entry
	if err := out.Decode(bytes.NewReader(in.Encode())); err != nil {
		test.Fatalf("Decode: %v", err)
	}
	if string(out.key) != "name" || string(out.val) != "Jssa" || out.op != opSet {
		test.Fatalf("got %+v, want key=name val=Jssa", out)
	}
}

// TestPersistence checks that data survives closeing and reopening the store
func TestPersistence(test *testing.T) {
	path := filepath.Join(test.TempDir(), "data.db")

	kv := &KV{Path: path}
	if err := kv.Open(); err != nil {
		test.Fatal(err)
	}
	if _, err := kv.Set([]byte("a"), []byte("apple")); err != nil {
		test.Fatal(err)
	}
	if _, err := kv.Set([]byte("b"), []byte("banana")); err != nil {
		test.Fatal(err)
	}
	if _, err := kv.Del([]byte("b")); err != nil {
		test.Fatal(err)
	}
	if err := kv.Close(); err != nil {
		test.Fatal(err)
	}

	kv2 := &KV{Path: path}
	if err := kv2.Open(); err != nil {
		test.Fatal(err)
	}
	defer func() { _ = kv2.Close() }()

	if val, ok, _ := kv2.Get([]byte("a")); !ok || string(val) != "apple" {
		test.Errorf("GET a = %q, %v; want apple, true", val, ok)
	}
	if _, ok, _ := kv2.Get([]byte("b")); ok {
		test.Error("b should stay deleted after restart")
	}
}
