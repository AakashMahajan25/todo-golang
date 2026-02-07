package main

import (
	"fmt"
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

	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		return err
	}

	fmt.Printf("Saved todos to file: %s\n", filename)
	return nil
}