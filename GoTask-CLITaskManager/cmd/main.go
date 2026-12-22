package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"GoTask-CLITaskManager/internal/storage"
	"GoTask-CLITaskManager/internal/task"
)

var menu = []string{"Add Task", "List Tasks", "Complete Task", "Delete Task", "Exit"}

func main() {
	tasks, err := storage.LoadTasks()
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
			tasks = task.AddTask(tasks, strings.TrimSpace(title))
			if err := storage.SaveTasks(tasks); err != nil {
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

			if err := storage.SaveTasks(tasks); err != nil {
				fmt.Println("Gagal menyimpan: ", err)
			}

			tasks = task.CompleteTask(tasks, id)
		case 4:
			fmt.Print("Nomor tugas yang dihapus.\n")
			id, err := ReadOption(reader)
			if err != nil {
				fmt.Println("Masukan angka yang valid.\n")
				continue
			}

			tasks = task.DeleteTask(tasks, id)
			if err := storage.SaveTasks(tasks); err != nil {
				fmt.Println("Gagal menyimpan: ", err)
			}
		case 5:
			if err := storage.SaveTasks(tasks); err != nil {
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

func ListTasks(tasks []task.Task) {
	if len(tasks) == 0 {
		fmt.Println("belum ada task.")
		return
	}

	for _, t := range tasks {
		fmt.Printf("ID: %d \n Title: %s \n Completed: %t\n", t.ID, t.Title, t.Completed)
	}
}
