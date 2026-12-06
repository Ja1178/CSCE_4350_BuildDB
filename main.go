package main 

import "fmt"

func main() {
	kv := &KV{}
	kv.Open()
	kv.Set([]byte ("a"), []byte("apple"))
	v, ok, _ := kv.Get([]byte("a"))
	fmt.Println(string(v), ok)
}
