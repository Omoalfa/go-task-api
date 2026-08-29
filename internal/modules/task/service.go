package task

import (
	"context"
	"errors"

	"github.com/Omoalfa/task-api/internal/modules/auth"
)

var ErrInvalidTitle = errors.New("invalid title: must be non-empty and less than 50 characters")

type Service interface {
	CreateTask(ctx context.Context, title string) (*Task, error)
	FindTaskByID(ctx context.Context, id int) (*Task, error)
	FindAllTasksByUserID(ctx context.Context) ([]*Task, error)
	UpdateTask(ctx context.Context, taskID int, task *Task) error
	DeleteTask(ctx context.Context, id int) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) CreateTask(ctx context.Context, title string) (*Task, error) {
	if title == "" || len(title) > 50 {
		return nil, ErrInvalidTitle
	}

	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		return nil, errors.New("user ID not found in context")
	}

	task := &Task{
		Title:  title,
		UserID: userID,
	}

	if err := s.repo.CreateTask(ctx, task); err != nil {
		return nil, err
	}

	return task, nil
}

func (s *service) FindTaskByID(ctx context.Context, id int) (*Task, error) {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		return nil, errors.New("user ID not found in context")
	}

	task, err := s.repo.FindByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	return task, nil
}

func (s *service) FindAllTasksByUserID(ctx context.Context) ([]*Task, error) {

	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		return nil, errors.New("user ID not found in context")
	}

	tasks, err := s.repo.FindAllByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func (s *service) UpdateTask(ctx context.Context, taskID int, task *Task) error {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		return errors.New("user ID not found in context")
	}

	return s.repo.UpdateTask(ctx, task, taskID, userID)
}

func (s *service) DeleteTask(ctx context.Context, id int) error {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		return errors.New("user ID not found in context")
	}

	return s.repo.DeleteTask(ctx, id, userID)
}
