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

func removeTodo(title string) {
	for id, todo := range todos {
		if todo.Title == title {
			delete(todos, id)
			fmt.Printf("Removed todo with title: %s\n", title)
			return
		}
	}
	fmt.Printf("No todo found with title: %s\n", title)
}

func listTodos() {
	fmt.Printf("Todo List:\n")
	for _, todo := range todos {
		fmt.Printf("- [%s] %s\n", todo.ID, todo.Title)
	}
}