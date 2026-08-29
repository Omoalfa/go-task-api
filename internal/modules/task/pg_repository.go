package task

import (
	"context"
	"database/sql"
	"errors"
)

var ErrTaskNotFound = errors.New("task not found")

type PGRepository struct {
	db *sql.DB
}

func NewPGRepository(db *sql.DB) *PGRepository {
	return &PGRepository{db: db}
}

func (r *PGRepository) CreateTask(ctx context.Context, task *Task) error {
	query := `
		INSERT INTO tasks (title, user_id, completed) 
		VALUES ($1, $2, $3) 
		RETURNING id, created_at`

	return r.db.QueryRowContext(ctx, query, task.Title, task.UserID, task.Completed).Scan(&task.ID, &task.CreatedAt)
}

func (r *PGRepository) FindByID(ctx context.Context, id int, userID int) (*Task, error) {
	query := `
		SELECT id, title, user_id, completed, created_at 
		FROM tasks 
		WHERE id = $1`

	task := &Task{}
	err := r.db.QueryRowContext(ctx, query, id, userID).Scan(&task.ID, &task.Title, &task.UserID, &task.Completed, &task.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}
	return task, nil
}

func (r *PGRepository) FindAllByUserID(ctx context.Context, userID int) ([]*Task, error) {
	query := `
		SELECT id, title, user_id, completed, created_at 
		FROM tasks 
		WHERE user_id = $1`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*Task
	for rows.Next() {
		task := &Task{}
		if err := rows.Scan(&task.ID, &task.Title, &task.UserID, &task.Completed, &task.CreatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (r *PGRepository) UpdateTask(ctx context.Context, task *Task, taskID int, userID int) error {
	query := `
		UPDATE tasks 
		SET title = $1, completed = $2 
		WHERE id = $3 AND user_id = $4`

	result, err := r.db.ExecContext(ctx, query, task.Title, task.Completed, taskID, userID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrTaskNotFound
	}

	return nil
}

func (r *PGRepository) DeleteTask(ctx context.Context, id int, userID int) error {
	query := `
		DELETE FROM tasks 
		WHERE id = $1 AND user_id = $2`

	result, err := r.db.ExecContext(ctx, query, id, userID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrTaskNotFound
	}

	return nil
}
