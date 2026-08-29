package task

import "time"

type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	UserID    int       `json:"user_id"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
}
