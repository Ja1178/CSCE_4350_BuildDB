# CSCE_4350_BuildDB
A persistent key-value store written in Go it reads Redis-style commands from standard input, writes every change to an append-only log file (data.db), and rebuilds its state from that log on startup.

BUILD AND RUN 
go build -o kvstore .
./kvstore

after its running type commands (one per line) and EXIT closes the program

COMMANDS 
SET - store a value 
GET - read a value 
DEL - delete a value
EXISTS - checks if a value/key exists
MSET - set several keys
MGET - read several keys 
INCR/DECR - add or subtract 1 
EXPIRE - set a time to live 
TTL - seconds left 
RANGE keys in lexicographic order 
BEGIN/COMMIT/ABORT - start, save, or discard a transaction
HSET - set a hash field
HGET - read a hash field
HGETALL - reads all field
LPUSH - add to the front
RPUSH - add to the end of list 
LRANGE - items from start to stop 
FLUSHDB - delete every key
EXIT - close the program


