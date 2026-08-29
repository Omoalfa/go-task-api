package task

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/Omoalfa/task-api/internal/response"
)

type CreateTaskRequest struct {
	Title string `json:"title"`
}

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {

	var req CreateTaskRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(
			w,
			"invalid request body",
			http.StatusBadRequest,
		)
		return
	}

	task, err := h.service.CreateTask(
		r.Context(),
		req.Title,
	)

	if err != nil {
		// map service errors to HTTP responses
		return
	}

	response.WriteJSON(w, http.StatusCreated, task)
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	taskID := r.PathValue("id")

	id, err := strconv.Atoi(taskID)
	if err != nil {
		response.WriteJSON(
			w,
			http.StatusBadRequest,
			nil,
		)
		return
	}

	task, err := h.service.FindTaskByID(r.Context(), id)
	if err != nil {
		if errors.As(err, ErrTaskNotFound) {
			response.WriteJSON(
				w,
				http.StatusBadRequest,
				err,
			)
			return
		}

		response.WriteJSON(
			w,
			http.StatusInternalServerError,
			nil,
		)
		return
	}

	response.WriteJSON(
		w,
		http.StatusOK,
		task,
	)
}

func (h *Handler) GetAllByUserID(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.service.FindAllTasksByUserID(r.Context())

	if err != nil {
		response.WriteJSON(
			w,
			http.StatusInternalServerError,
			nil,
		)
		return
	}

	response.WriteJSON(
		w,
		http.StatusOK,
		tasks,
	)
	return
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	taskID := r.PathValue("id")

	id, err := strconv.Atoi(taskID)
	if err != nil {
		response.WriteJSON(
			w,
			http.StatusBadGateway,
			nil,
		)
		return
	}

	var task *Task = &Task{}

	json.NewDecoder(r.Body).Decode(task)

	if err := h.service.UpdateTask(r.Context(), id, task); err != nil {
		if errors.As(err, ErrTaskNotFound) {
			response.WriteJSON(
				w,
				http.StatusBadRequest,
				err,
			)
			return
		}

		response.WriteJSON(
			w,
			http.StatusInternalServerError,
			nil,
		)
		return
	}

	response.WriteJSON(
		w,
		http.StatusOK,
		map[string]string{"message": "Task updated successfully"},
	)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	taskID := r.PathValue("id")

	id, err := strconv.Atoi(taskID)
	if err != nil {
		response.WriteJSON(
			w,
			http.StatusBadGateway,
			nil,
		)
		return
	}

	if err := h.service.DeleteTask(r.Context(), id); err != nil {
		if errors.As(err, ErrTaskNotFound) {
			response.WriteJSON(
				w,
				http.StatusBadRequest,
				err,
			)
			return
		}

		response.WriteJSON(
			w,
			http.StatusInternalServerError,
			nil,
		)
		return
	}

	response.WriteJSON(
		w,
		http.StatusOK,
		map[string]string{"message": "Task deleted successfully"},
	)
}
