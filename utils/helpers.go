package utils

import (
	"fmt"
	"os"
	"path/filepath"
	
)

func GetDataFilePath() string {
	dir, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("Gagal mendapatkan direktori home:", err)
		return "tasks.json"
	}

	return filepath.Join(dir, "tasks.json")
}
