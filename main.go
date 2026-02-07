package main

import "fmt"

func main() {
	fmt.Println("Welcome to the Todo List App!")

	addTodo("Buy groceries")
	addTodo("Walk the dog")
	addTodo("Read a book")

	listTodos()

	removeTodo("Buy groceries")

	listTodos()

	saveTodos(filename)
}
