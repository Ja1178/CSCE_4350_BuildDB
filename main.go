package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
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

	case "MSET":
		if len(args) == 0 || len(args)%2 != 0 {
			return "ERR wrong number of arguments"
		}
		for i := 0; i < len(args); i += 2 {
			if _, err := kv.Set([]byte(args[i]), []byte(args[i+1])); err != nil {
				return "ERR " + err.Error()
			}
		}
		return "OK"

	case "MGET":
		if len(args) == 0 {
			return "ERR wrong number of arguments"
		}
		lines := make([]string, len(args))
		for i, key := range args {
			if val, ok, _ := kv.Get([]byte(key)); ok {
				lines[i] = string(val)
			}
		}
		return strings.Join(lines, "\n")

	case "INCR", "DECR":
		if len(args) != 1 {
			return "ERR wrong number of arguments"
		}
		n := 0
		if val, ok, _ := kv.Get([]byte(args[0])); ok {
			parsed, err := strconv.Atoi(string(val))
			if err != nil {
				return "ERR value is not an integer"
			}
			n = parsed
		}
		if cmd == "INCR" {
			n++
		} else {
			n--
		}
		if _, err := kv.Set([]byte(args[0]), []byte(strconv.Itoa(n))); err != nil {
			return "ERR " + err.Error()
		}
		return strconv.Itoa(n)

	case "FLUSHDB":
		for _, key := range kv.Keys() {
			if _, err := kv.Del([]byte(key)); err != nil {
				return "ERR " + err.Error()
			}
		}
		return "OK"

	case "RANGE":
		if len(args) != 2 {
			return "ERR wrong number of arguments"
		}
		start, end := unquote(args[0]), unquote(args[1])
		var lines []string
		for _, key := range kv.Keys() {
			if (start == "" || key >= start) && (end == "" || key <= end) {
				lines = append(lines, key)
			}
		}
		lines = append(lines, "END")
		return strings.Join(lines, "\n")

	case "BEGIN", "COMMIT", "ABORT":
		if len(args) != 0 {
			return "ERR wrong number of arguments"
		}
		var err error
		switch cmd {
		case "BEGIN":
			err = kv.Begin()
		case "COMMIT":
			err = kv.Commit()
		case "ABORT":
			err = kv.Abort()
		}
		if err != nil {
			return "ERR " + err.Error()
		}
		return "OK"

	case "EXPIRE":
		if len(args) != 2 {
			return "ERR wrong number of arguments"
		}
		seconds, err := strconv.Atoi(args[1])
		if err != nil {
			return "ERR seconds must be an integer"
		}
		ok, err := kv.Expire([]byte(args[0]), seconds)
		if err != nil {
			return "ERR " + err.Error()
		}
		if ok {
			return "1"
		}
		return "0"

	case "TTL":
		if len(args) != 1 {
			return " ERR wrong numnber of arguments"
		}
		return strconv.Itoa(kv.TTL([]byte(args[0])))

	case "HSET":
		if len(args) != 3 {
			return "ERR wrong number of arguments"
		}
		added, err := kv.HSet([]byte(args[0]), args[1], args[2])
		if err != nil {
			return "ERR " + err.Error()
		}
		return strconv.Itoa(added)

	case "HGET":
		if len(args) != 2 {
			return "ERR wrong number of arguments"
		}
		value, _ := kv.HGet([]byte(args[0]), args[1])
		return value

	case "HGETALL":
		if len(args) != 1 {
			return "ERR wrong number of arguments"
		}
		var lines []string
		for _, p := range kv.HGetAll([]byte(args[0])) {
			lines = append(lines, p.field, p.value)
		}
		return strings.Join(lines, "\n")

	case "LPUSH", "RPUSH":
		if len(args) != 2 {
			return "ERR wrong number of arguments"
		}
		push := kv.RPush
		if cmd == "LPUSH" {
			push = kv.LPush
		}
		length, err := push([]byte(args[0]), args[1])
		if err != nil {
			return "ERR " + err.Error()
		}
		return strconv.Itoa(length)

	case "LPOP":
		if len(args) != 1 {
			return "ERR wrong number of arguments"
		}
		item, _, err := kv.LPop([]byte(args[0]))
		if err != nil {
			return "ERR" + err.Error()
		}
		return item

	case "LRANGE":
		if len(args) != 3 {
			return "ERR wrong number of arguments"
		}
		start, err1 := strconv.Atoi(args[1])
		stop, err2 := strconv.Atoi(args[2])
		if err1 != nil || err2 != nil {
			return "ERR start and stop must be integers"
		}
		return strings.Join(kv.LRange([]byte(args[0]), start, stop), "\n")
	default:
		return "ERR unkown command"
	}
}

// unquote turns the literal argument "" into an empty string used for RANGE case
func unquote(s string) string {
	return strings.Trim(s, "\"")
}
