package main

import (
	"os"
	"encoding/json"
)

var todos = make(map[string]Todo)

var filename = "todos.json"

func saveTodos(filename string) error {
	data, err := json.MarshalIndent(todos, "", " ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}