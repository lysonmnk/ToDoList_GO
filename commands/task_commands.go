	package commands

	import (
		"fmt"
		"todo-cli/models"
		"todo-cli/storage"
	)

	func AddTask(title string) {
		task := models.NewTask(len(storage.Todos)+1, title)
		storage.Todos = append(storage.Todos, task)
		storage.SaveToFile()
		fmt.Println("Task berhasil ditambahkan!")
	}

	func ListTasks() {
		if len(storage.Todos) == 0 {
			fmt.Println("Belum ada task.")
			return
		}

		fmt.Println("Daftar Task:")
		for _, task := range storage.Todos {
			status := "[x]"
			if task.Completed {
				status = "[✓]"
			}
			fmt.Printf("%d. %s [%s]\n", task.ID, task.Title, status)
		}
	}

	func CompleteTask(id int) {
		for i, task := range storage.Todos {
			if task.ID == id {
				storage.Todos[i].MarkAsDone()
				storage.SaveToFile()
				fmt.Println("Task selesai!")
				return
			}
		}
		fmt.Println("Task tidak ditemukan.")
	}

	func DeleteTask(id int) {
		for i, task := range storage.Todos {
			if task.ID == id {
				storage.Todos = append(storage.Todos[:i], storage.Todos[i+1:]...)
				storage.SaveToFile()
				fmt.Println("Task berhasil dihapus!")
				return
			}
		}
		fmt.Println("Task tidak ditemukan.")
	}
