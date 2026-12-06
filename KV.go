package main

import (
	"bytes"
	"encoding/binary"
)

type node struct {
	key  string
	val  []byte
	next *node
}
type KV struct {
	head *node
}

// opens file or enmpty
func (kv *KV) Open() error {
	kv.head = nil //empty
	return nil
}

// close file func
func (kv *KV) Close() error { return nil }

// get scans the list linearly for key
func (kv *KV) Get(key []byte) (val []byte, ok bool, err error) {
	k := string(key)
	for n := kv.head; n != nil; n = n.next {
		if n.key == k {
			return n.val, true, nil
		}
	}
	return nil, false, nil
}

// Set inserts or overwites key
func (kv *KV) Set(key []byte, val []byte) (updated bool, err error) {
	k := string(key)
	val = append([]byte(nil), val...)
	p := &kv.head
	for *p != nil && (*p).key < k {
		p = &(*p).next
	}
	if *p != nil && (*p).key == k {
		updated = !bytes.Equal((*p).val, val)
		(*p).val = val
		return updated, nil
	}
	*p = &node{key: k, val: val, next: *p}
	return true, nil
}

// del or unlinks key from the list
func (kv *KV) Del(key []byte) (deleted bool, err error) {
	k := string(key)
	for p := &kv.head; *p != nil; p = &(*p).next {
		if (*p).key == k {
			*p = (*p).next
			return true, nil
		}
	}
	return false, nil
}

type Entry struct {
	key     []byte
	val     []byte
	deleted bool
}

func (ent *Entry) Encode() []byte {
	data := make([]byte, 4+4+1+len(ent.key)+len(ent.val))
	binary.LittleEndian.PutUint32(data[0:4], uint32(len(ent.key)))
	binary.LittleEndian.PutUint32(data[4:8], uint32(len(ent.val)))

	if ent.deleted {
		data[8] = 1
	}
	copy(data[9:], ent.key)
	copy(data[9+len(ent.key):], ent.val)
	return data

}
