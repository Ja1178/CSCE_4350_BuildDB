package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	kv := &KV{Path: "data.db"}
	if err := kv.Open(); err != nil {
		fmt.Println("Open:", err)
		os.Exit(1)
	}
	defer func() {
		if err := kv.Close(); err != nil {
			fmt.Fprintln(os.Stderr, "close:", err)
		}
	}()

	// reads one command per line until exit or no more inputs
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		args := strings.Fields(scanner.Text())
		if len(args) == 0 {
			continue
		}
		cmd := strings.ToUpper(args[0])
		if cmd == "EXIT" {
			return
		}
		fmt.Println(handle(kv, cmd, args[1:]))
	}
}

// handle runs one command and returns the text to print
func handle(kv *KV, cmd string, args []string) string {
	switch cmd {
	case "SET":
		if len(args) != 2 {
			return "ERR wrong number of arguments/args"
		}
		if _, err := kv.Set([]byte(args[0]), []byte(args[1])); err != nil {
			return "ERR " + err.Error()
		}
		return "OK"
	case "GET":
		if len(args) != 1 {
			return "ERR wrong number of arguments"
		}
		val, ok, _ := kv.Get([]byte(args[0]))
		if !ok {
			return ""
		}
		return string(val)
	case "DEL":
		if len(args) != 1 {
			return "ERR Wrong number of arguments"
		}
		deleted, err := kv.Del([]byte(args[0]))
		if err != nil {
			return "ERR " + err.Error()
		}
		if deleted {
			return "1"
		}
		return "0"
	case "EXISTS":
		if len(args) != 1 {
			return "ERR wrong number of arguments"
		}
		if _, ok, _ := kv.Get([]byte(args[0])); ok {
			return "1"
		}
		return "0"
	default:
		return "ERR unkown command"
	}
}
