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

	err := server.Start()
	fmt.Printf("Started GRedis Server at port %s\n", defaultAddr)
	
	defer server.Close()

	if err != nil {
		fmt.Printf("Error starting server %v\n", err)
		return
	}
}
