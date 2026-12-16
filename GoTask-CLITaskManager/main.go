package main

import "fmt"

type Task struct {
	ID        int
	Title     string
	Completed bool
}

func main() {
	t := Task{
		ID:        1,
		Title:     "Learning golang",
		Completed: false,
	}
	t.Completed = true
	fmt.Printf("Task ID: %d:\n Task Tittle: %s\n Task Completed: %t\n", t.ID, t.Title, t.Completed)
}
