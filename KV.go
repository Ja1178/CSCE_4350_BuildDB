package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"os"
)

// linked list to see whats in each node
type node struct {
	key  string
	val  []byte
	next *node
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
		if ent.deleted {
			kv.memDel(ent.key)
		} else {
			kv.memSet(ent.key, ent.val)
		}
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
		if string(kv.pending[i].key) == string(key) {
			if kv.pending[i].deleted {
				return nil, false, nil
			}
			return kv.pending[i].val, true, nil
		}
	}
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
	if kv.inTransaction {
		kv.pending = append(kv.pending, Entry{key: copyBytes(key), val: copyBytes(val)})
		return true, nil
	}
	if err := kv.appendLog(&Entry{key: key, val: val}); err != nil {
		return false, err
	}
	return kv.memSet(key, val), nil
}

// del or unlinks key from the list
func (kv *KV) Del(key []byte) (deleted bool, err error) {
	if _, ok, _ := kv.Get(key); !ok {
		return false, nil // nothing to delete, wont log anything
	}
	if kv.inTransaction {
		kv.pending = append(kv.pending, Entry{key: copyBytes(key), deleted: true})
		return true, nil
	}
	if err := kv.appendLog(&Entry{key: key, deleted: true}); err != nil {
		return false, err
	}
	return kv.memDel(key), nil
}

// appendLog writes one entry to file and syncs it
func (kv *KV) appendLog(ent *Entry) error {
	if _, err := kv.file.Write(ent.Encode()); err != nil {
		return err
	}
	return kv.file.Sync()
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
	ent.deleted = header[8] == 1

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
		keys = append(keys, n.key)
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
		if ent.deleted {
			kv.memDel(ent.key)
		} else {
			kv.memSet(ent.key, ent.val)
		}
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
