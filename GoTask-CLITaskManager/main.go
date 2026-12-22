package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Task struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

var menu = []string{"Add Task", "List Tasks", "Complete Task", "Delete Task", "Exit"}

func main() {
	tasks, err := LoadTasks()
	if err != nil {
		fmt.Println("Gagal memuat data.")
		return
	}

	reader := bufio.NewReader(os.Stdin)

	for {
		ShowMenu()

		options, err := ReadOption(reader)
		if err != nil {
			fmt.Println("Masukan angka yang valid.")
			continue
		}

		switch options {
		case 1:
			fmt.Print("Judul tugas: ")
			title, _ := reader.ReadString('\n')
			tasks = AddTask(tasks, strings.TrimSpace(title))
			if err := SaveTasks(tasks); err != nil {
				fmt.Println("Gagal menyimpan: ", err)
			}
		case 2:
			ListTasks(tasks)
		case 3:
			fmt.Print("Nomor tugas yang selesai.\n")
			id, err := ReadOption(reader)
			if err != nil {
				fmt.Println("Masukan angka yang valid.\n")
				continue
			}

			if err := SaveTasks(tasks); err != nil {
				fmt.Println("Gagal menyimpan: ", err)
			}

			tasks = CompleteTask(tasks, id)
		case 4:
			fmt.Print("Nomor tugas yang dihapus.\n")
			id, err := ReadOption(reader)
			if err != nil {
				fmt.Println("Masukan angka yang valid.\n")
				continue
			}

			tasks = DeleteTask(tasks, id)
			if err := SaveTasks(tasks); err != nil {
				fmt.Println("Gagal menyimpan: ", err)
			}
		case 5:
			if err := SaveTasks(tasks); err != nil {
				fmt.Println("Gagal menyimpan: ", err)
			}
			fmt.Println("Exit.")
			return
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func ShowMenu() {
	fmt.Println("\n===== GO TASK =====")
	for i, item := range menu {
		fmt.Printf("%d. %s\n", i+1, item)
	}
}

func ReadOption(reader *bufio.Reader) (int, error) {
	fmt.Print("Pilih menu: ")
	input, _ := reader.ReadString('\n')
	return strconv.Atoi(strings.TrimSpace(input))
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

func SaveTasks(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", " ")
	if err != nil {
		return err
	}

	return os.WriteFile("tasks.json", data, 0644)
}

func LoadTasks() ([]Task, error) {
	data, err := os.ReadFile("tasks.json")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []Task{}, nil
		}

		return nil, err
	}

	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}

	return tasks, nil
}
