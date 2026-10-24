package main

import "fmt"

const defaultAddr = ":3040"

func main() {
	fmt.Println("Starting GRedis")
	//	simulating startup
	fmt.Println("GRedis started at port ", defaultAddr)
}
