package task

import "context"

type Repository interface {
	CreateTask(ctx context.Context, task *Task) error
	FindByID(ctx context.Context, id int, userID int) (*Task, error)
	FindAllByUserID(ctx context.Context, userID int) ([]*Task, error)
	UpdateTask(ctx context.Context, task *Task, taskID int, userID int) error
	DeleteTask(ctx context.Context, id int, userID int) error
}
