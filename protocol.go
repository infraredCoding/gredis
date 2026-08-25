package main

import (
	"fmt"
	"log/slog"
	"strconv"
	"strings"
)

type Command struct {
	Type, Key, Value string
	ValueType        string
}

func Deserialize(rawMsg []byte, cmd *Command) error {
	if rawMsg[0] == '*' {
		msgStr := string(rawMsg)
		splits := strings.Split(msgStr, "\r\n")

		l, err := strconv.Atoi(splits[0][1:])
		if err != nil {
			slog.Error("Invalid length of array", "err", err, "l", l)
		}

		if splits[1][0] == '$' {
			//	bulk string type
			bulkStringLength, err := strconv.Atoi(splits[1][1:])
			if err != nil {
				slog.Error("Invalid length of bulkstring", "err", err, "bulkStringLength", bulkStringLength)
				return err
			}
			if splits[2] == "GET" {
				keyType := splits[3][0]
				if keyType != '$' {
					slog.Error("key must be string")
					return err
				}
				key := splits[4]
				fmt.Println("simulate fetching val of key=", key)

				cmd.Type = "GET"
				cmd.Key = key

			} else if splits[2] == "SET" {
				keyType := splits[3][0]
				if keyType != '$' {
					slog.Error("key must be string")
					return err
				}
				key := splits[4]
				val := splits[6]

				cmd.Type = "SET"
				cmd.Key = key
				cmd.Value = val

				switch splits[5][0] {
				case ':':
					cmd.ValueType = "Int"
				case '#':
					cmd.ValueType = "Bool"
				case '$':
					cmd.ValueType = "Str"
				}
				fmt.Println("SET simulate setting val of ", key, "=", val)
			}

		}
	}
	return nil
}
