package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"todo-cli/commands"
	"todo-cli/storage"
)

func main() {
	// pastikan data lama dimuat
	storage.LoadFromFile()

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\nPilih perintah:")
		fmt.Println("1. Tambah task")
		fmt.Println("2. Lihat task")
		fmt.Println("3. Tandai selesai")
		fmt.Println("4. Hapus task")
		fmt.Println("5. Keluar")
		fmt.Print("Pilih Yang Instruksi yang akan di lakukan (1-5): ")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		switch input {
		case "1":
			fmt.Print("Masukkan nama task: ")
			title, _ := reader.ReadString('\n')
			title = strings.TrimSpace(title)
			commands.AddTask(title)

		case "2":
			commands.ListTasks()

		case "3":
			fmt.Print("Masukkan ID task yang selesai: ")
			idStr, _ := reader.ReadString('\n')
			idStr = strings.TrimSpace(idStr)
			id, err := strconv.Atoi(idStr)
			if err != nil {
				fmt.Println("ID harus berupa angka!")
				continue
			}
			commands.CompleteTask(id)

		case "4":
			fmt.Print("Masukkan ID task yang akan dihapus: ")
			idStr, _ := reader.ReadString('\n')
			idStr = strings.TrimSpace(idStr)
			id, err := strconv.Atoi(idStr)
			if err != nil {
				fmt.Println("ID harus berupa angka!")
				continue
			}
			commands.DeleteTask(id)

		case "5":
			fmt.Println("Keluar dari aplikasi. Sampai jumpa!")
			return

		default:
			fmt.Println("Pilihan tidak valid. Coba lagi.")
		}
	}
}
