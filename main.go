package main

import "fmt"

func main() {
	kv := &KV{Path: "data.db"}
	if err := kv.Open(); err != nil {
		fmt.Println("Open:", err)
		return
	}
	defer kv.Close()

//	kv.Set([]byte("a"), []byte("apple"))
	v, ok, _ := kv.Get([]byte("a"))
	fmt.Println(string(v), ok)
}
