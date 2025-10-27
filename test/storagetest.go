package test

import (
	"encoding/json"
	"os"
	"testing"
	"todo-cli/models"
	
)

func TestSaveAndLoadTasks(t *testing.T) {
	tmpFile := "test_tasks.json"

	tasks := []models.Task{
		{ID: 1, Title: "Latihan untuk menjadi engeneer", Completed: false},
		{ID: 2, Title: "Pengen Punya Startup kyak google", Completed: true},
	}

	file, err := os.Create(tmpFile)
	if err != nil {
		t.Fatalf("Gagal membuat file sementara: %v", err)
	}
	defer os.Remove(tmpFile) 

	err = json.NewEncoder(file).Encode(tasks)
	if err != nil {
		t.Fatalf("Gagal menulis JSON: %v", err)
	}
	file.Close()

	file, err = os.Open(tmpFile)
	if err != nil {
		t.Fatalf("Gagal membuka file sementara: %v", err)
	}
	defer file.Close()

	var loadedTasks []models.Task
	err = json.NewDecoder(file).Decode(&loadedTasks)
	if err != nil {
		t.Fatalf("Gagal decode JSON: %v", err)
	}

	if len(loadedTasks) != len(tasks) {
		t.Fatalf("Jumlah tugas tidak sama: dapat %d, seharusnya %d", len(loadedTasks), len(tasks))
	}
}
