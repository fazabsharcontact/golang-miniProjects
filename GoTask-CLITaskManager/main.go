package main

import "fmt"

type Task struct {
	ID        int
	Title     string
	Completed bool
}

func main() {
	tasks := []Task{
		{
			ID:        1,
			Title:     "Belajar Dasar Go",
			Completed: true,
		},
		{
			ID:        2,
			Title:     "Belajar Syntax Go",
			Completed: false,
		},
		{
			ID:        3,
			Title:     "Belajar Go Lanjutan",
			Completed: false,
		},
	}

	fmt.Println(tasks)
}
