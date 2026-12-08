package main

import (
	"flag"
	"fmt"
	"gredis/conn"
	"gredis/store"
	"time"
)

const defaultAddr = ":6379"

func main() {
	fmt.Println("Starting GRedis")
	var storer store.Storer

	storeType := flag.String("store", "kv", "Store Type: kv, ttl")

	switch *storeType {
	case "kv":
		storer = store.NewStore()
	case "ttl":
		storer = store.NewTTLStore(5 * time.Minute)
	default:
		fmt.Printf("Unknown store type: %s", *storeType)
		return
	}

	server := conn.NewGRedServer(defaultAddr, &storer)

	server.Start()
	defer server.Close()
}
