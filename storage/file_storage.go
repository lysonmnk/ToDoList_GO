package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"todo-cli/models"
	"todo-cli/config"
	
)

var Todos []models.Task

func LoadFromFile() {
	file, err := os.Open(config.DataFile)
	if err != nil {
		if os.IsNotExist(err) {
			Todos = []models.Task{}
			return
		}
		fmt.Println("Gagal membuka file:", err)
		return
	}
	defer file.Close()

	err = json.NewDecoder(file).Decode(&Todos)
	if err != nil {
		fmt.Println("Gagal membaca data JSON:", err)
		Todos = []models.Task{}
	}
}
	
func SaveToFile() {
	file, err := os.Create(config.DataFile)
	if err != nil {
		fmt.Println("Gagal membuat file:", err)
		return
	}
	defer file.Close()

	err = json.NewEncoder(file).Encode(Todos)
	if err != nil {
		fmt.Println("Gagal menyimpan data:", err)
	}
}




