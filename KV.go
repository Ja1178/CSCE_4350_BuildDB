package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"time"
)

const (
	opSet    byte = 0 //set key to val
	opDel    byte = 1 //delete key
	opExpire byte = 2 //val holds the expiry time
)

// linked list to see whats in each node
type node struct {
	key      string
	val      []byte
	next     *node
	expireAt int64
}
type KV struct {
	Path string   // log file name
	file *os.File //opens log file
	head *node    // head of linked list

	inTransaction bool
	pending       []Entry
}

// opens file or enmpty
func (kv *KV) Open() error {
	file, err := os.OpenFile(kv.Path, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	kv.file = file
	kv.head = nil //empty

	for {
		var ent Entry
		err := ent.Decode(kv.file)
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		kv.apply(ent)
	}
	return nil
}

// close file func
func (kv *KV) Close() error {
	if kv.file == nil {
		return nil
	}
	return kv.file.Close()
}

// get scans the list linearly for key
func (kv *KV) Get(key []byte) (val []byte, ok bool, err error) {
	for i := len(kv.pending) - 1; i >= 0; i-- {
		if string(kv.pending[i].key) == string(key) && kv.pending[i].op != opExpire {
			if kv.pending[i].op == opDel {
				return nil, false, nil
			}
			return kv.pending[i].val, true, nil
		}
	}
	n := kv.find(string(key))
	if n == nil || n.expired() {
		return nil, false, nil 
	}
	return n.val, true, nil
}

// Set writes the change to the changelog then updates memory. inside a
// Transaction it only records the change pending
func (kv *KV) Set(key []byte, val []byte) (updated bool, err error) {
	ent := Entry{key: copyBytes(key), val: copyBytes(val), op: opSet}
	if err := kv.write(ent); err != nil {
		return false, err
	}
	return true, nil
}

// del or unlinks key from the list
func (kv *KV) Del(key []byte) (deleted bool, err error) {
	if _, ok, _ := kv.Get(key); !ok {
		return false, nil // nothing to delete, wont log anything
	}
	if err := kv.write(Entry{key: copyBytes(key), op: opDel}); err != nil {
		return false, err
	}
	return true, nil
}

// memSet inserts or overwites key in the sorted list
func (kv *KV) memSet(key []byte, val []byte) (updated bool) {
	k := string(key)
	val = append([]byte(nil), val...)
	p := &kv.head // pointer is at head
	for *p != nil && (*p).key < k {
		p = &(*p).next
	}
	if *p != nil && (*p).key == k {
		updated = !bytes.Equal((*p).val, val)
		(*p).val = val
		(*p).expireAt = 0
		return updated
	}
	*p = &node{key: k, val: val, next: *p}
	return true
}

// memDel unlinks key frpm the list
func (kv *KV) memDel(key []byte) (delete bool) {
	k := string(key)
	for p := &kv.head; *p != nil; p = &(*p).next {
		if (*p).key == k {
			*p = (*p).next
			return true
		}
	}
	return false
}

type Entry struct {
	key []byte
	val []byte
	op  byte //opSet, OpDel, or opExpire
}

func (ent *Entry) Encode() []byte {
	data := make([]byte, 4+4+1+len(ent.key)+len(ent.val))
	binary.LittleEndian.PutUint32(data[0:4], uint32(len(ent.key)))
	binary.LittleEndian.PutUint32(data[4:8], uint32(len(ent.val)))

	data[8] = ent.op

	copy(data[9:], ent.key)
	copy(data[9+len(ent.key):], ent.val)
	return data
}

// errBadEntry gives notice if entry is every interupted
var errBadEntry = errors.New("bad log entry")

// Decode reads one entry from reader
func (ent *Entry) Decode(reader io.Reader) error {
	var header [9]byte
	if _, err := io.ReadFull(reader, header[:]); err != nil {
		if err == io.ErrUnexpectedEOF {
			return errBadEntry
		}
		return err // io.EOF when the file ends cleanly
	}
	klen := binary.LittleEndian.Uint32(header[0:4])
	vlen := binary.LittleEndian.Uint32(header[4:8])
	ent.op = header[8]

	data := make([]byte, klen+vlen)
	if _, err := io.ReadFull(reader, data); err != nil {
		return errBadEntry
	}
	ent.key = data[:klen]
	ent.val = data[klen:]
	return nil
}

// keys returns every key in sorted list
func (kv *KV) Keys() []string {
	var keys []string
	for n := kv.head; n != nil; n = n.next {
		if !n.expired() {
			keys = append(keys, n.key)
		}
	}
	return keys
}

// Begin starts a inTransaction
func (kv *KV) Begin() error {
	if kv.inTransaction {
		return errors.New("inTransaction already open")
	}
	kv.inTransaction = true
	kv.pending = nil
	return nil
}

// commit writes every pending change to the log in one write and applies them to memory
func (kv *KV) Commit() error {
	if !kv.inTransaction {
		return errors.New("no inTransaction open")
	}
	var buf []byte
	for i := range kv.pending {
		buf = append(buf, kv.pending[i].Encode()...)
	}
	if _, err := kv.file.Write(buf); err != nil {
		return err
	}
	if err := kv.file.Sync(); err != nil {
		return err
	}
	for _, ent := range kv.pending {
		kv.apply(ent)
	}
	kv.inTransaction = false
	kv.pending = nil
	return nil
}

// abort throws away every pending change
func (kv *KV) Abort() error {
	if !kv.inTransaction {
		return errors.New("no inTransaction open")
	}
	kv.inTransaction = false
	kv.pending = nil
	return nil
}

// copyBytes returns a private copy of byte, so later changes to the caller buffer can change it
func copyBytes(b []byte) []byte {
	return append([]byte(nil), b...)
}

// write records one change, in pending during a inTransaction, otherwise in the log and then in memory
func (kv *KV) write(ent Entry) error {
	if kv.inTransaction {
		kv.pending = append(kv.pending, ent)
		return nil
	}
	if _, err := kv.file.Write(ent.Encode()); err != nil {
		return err
	}
	if err := kv.file.Sync(); err != nil {
		return err
	}
	kv.apply(ent)
	return nil
}

// apply performs one logged change on the in memory list, Replay, commit adn write all go through here
func (kv *KV) apply(ent Entry) {
	switch ent.op {
	case opSet:
		kv.memSet(ent.key, ent.val)
	case opDel:
		kv.memDel(ent.key)
	case opExpire:
		if n := kv.find(string(ent.key)); n != nil && len(ent.val) == 8 {
			n.expireAt = int64(binary.LittleEndian.Uint64(ent.val))
		}
	}
}

// find returns the node for key, or nil if it is not in the list
func (kv *KV) find(key string) *node {
	for n := kv.head; n != nil; n = n.next {
		if n.key == key {
			return n
		}
	}
	return nil
}

// expired reports whether the node expiry time has passed
func (n *node) expired() bool {
	return n.expireAt != 0 && time.Now().UnixMilli() >= n.expireAt
}

// Expire makes key disappear after the given number of seconds and returns false if key does not exist
func (kv *KV) Expire(key []byte, seconds int) (ok bool, err error) {
	if _, ok, _ := kv.Get(key); !ok {
		return false, nil
	}
	at := time.Now().Add(time.Duration(seconds) * time.Second).UnixMilli()
	val := make([]byte, 8)
	binary.LittleEndian.PutUint64(val, uint64(at))
	if err := kv.write(Entry{key: copyBytes(key), val: val, op: opExpire}); err != nil {
		return false, err
	}
	return true, nil
}

// TTL returns the seconds left before key expires, -1 if it has no expiry
// or -2 if it does not exist or already expired
func (kv *KV) TTL(key []byte) int {
	n := kv.find(string(key))
	if n == nil || n.expired() {
		return -2
	}
	if n.expireAt == 0 {
		return -1
	}
	ms := n.expireAt - time.Now().UnixMilli()
	return int((ms + 999) / 1000)
}
