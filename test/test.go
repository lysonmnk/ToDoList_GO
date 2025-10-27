package test

import (
	"testing"
	"time"
	"todo-cli/models"
)

func TestNewTask(t *testing.T) {
	task := models.NewTask(1, "Belajar Golang")

	if task.ID != 1 {
		t.Errorf("ID tidak sesuai, dapat %d", task.ID)
	}
	if task.Title != "Belajar Golang" {
		t.Errorf("Title tidak sesuai, dapat %s", task.Title)
	}
	if task.Completed {
		t.Error("Task seharusnya belum selesai (Completed harus false)")
	}
	if time.Since(task.CreatedAt) > time.Second {
		t.Error("CreatedAt tampaknya tidak diinisialisasi dengan benar")
	}
}
