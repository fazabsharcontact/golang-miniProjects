package task

import (
	"fmt"
)

type Task struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

func AddTask(tasks []Task, title string) []Task {
	newID := 1
	if len(tasks) > 0 {
		newID = tasks[len(tasks)-1].ID + 1
	}

	newTask := Task{
		ID:        newID,
		Title:     title,
		Completed: false,
	}

	return append(tasks, newTask)
}

func CompleteTask(tasks []Task, id int) []Task {
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Completed = true
			return tasks
		}
	}

	fmt.Println("task tidak ditemukan.")
	return tasks
}

func DeleteTask(tasks []Task, id int) []Task {
	for i := range tasks {
		if tasks[i].ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			return tasks
		}
	}

	fmt.Println("task tidak ditemukan.")
	return tasks
}
