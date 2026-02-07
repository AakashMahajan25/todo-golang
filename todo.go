package main

import (
	"fmt"
	"github.com/google/uuid"
)

type Todo struct {
	ID        string
	Title     string
	Completed bool
}

func addTodo(title string) {
	todo := Todo{
		ID:        uuid.NewString(),
		Title:     title,
		Completed: false,
	}
	todos[todo.ID] = todo
	fmt.Printf("Added todo: %s\n", todo.Title)
}

func removeTodo(id string) {
	delete(todos, id)
	fmt.Printf("Removed todo with ID: %s\n", id)
}

func listTodos() {
	fmt.Printf("Todo List:\n")
	for _, todo := range todos {
		fmt.Printf("- [%s] %s\n", todo.ID, todo.Title)
	}
}