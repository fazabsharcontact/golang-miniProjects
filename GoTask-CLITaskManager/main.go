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

	fmt.Println("===== TASK LIST =====")

	tasks = DeleteTask(tasks, 1)
	// tasks = CompleteTask(tasks, 3)
	// tasks = AddTask(tasks, "Belajar backend")

	ListTasks(tasks)
}

func ListTasks(tasks []Task) {
	if len(tasks) == 0 {
		fmt.Println("belum ada task.")
		return
	}

	for _, t := range tasks {
		fmt.Printf("ID: %d \n Title: %s \n Completed: %t\n", t.ID, t.Title, t.Completed)
	}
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
