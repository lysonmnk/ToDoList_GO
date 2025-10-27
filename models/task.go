package models

import (
	
	"time"

)


type Task struct {
	ID          int       `json:"id"`           
	Title       string    `json:"title"`       
	Completed   bool      `json:"completed"`    
	CreatedAt   time.Time `json:"created_at"`  
	CompletedAt time.Time `json:"completed_at"` 
}


func NewTask(id int, title string) Task {
	return Task{
		ID:        id,
		Title:     title,
		Completed: false,
		CreatedAt: time.Now(),
	}
}

func (t *Task) MarkAsDone() {
	t.Completed = true
	t.CompletedAt = time.Now()
}

func (t *Task) MarkAsUnDone() {
	t.Completed = false
	t.CompletedAt = time.Time{}
}

func (t Task) Display() string {
	status := "[x]"
	if t.Completed {
		status = "[✓]"
	}
	return status + " - " + t.Title
}
