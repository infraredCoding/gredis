package main

import (
	"fmt"
	"gredis/parser"
)

const defaultAddr = ":3040"

func main() {
	fmt.Println("Starting GRedis")
	//	simulating startup
	payload := []byte("*2\r\n$3\r\nSET\r\n$3\r\nkey\r\n$3\r\nval\r\n")
	cmd, err := parser.Deserialize(payload)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(cmd.Op, cmd.Key, cmd.Value)

	bytes, _ := parser.Serialize(cmd)
	fmt.Println(bytes)
	fmt.Println(string(bytes))

	fmt.Println("GRedis started at port ", defaultAddr)
}
