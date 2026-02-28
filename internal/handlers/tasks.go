package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"tasks-api/internal/models"
	"tasks-api/internal/response"
	"tasks-api/internal/storage"
)

type Handler struct{ Store storage.Storage }

func New(s storage.Storage) *Handler { return &Handler{Store: s} }

// /tasks (GET, POST)
func (h *Handler) TasksCollection(w http.ResponseWriter, r *http.Request) {
	// TODO: реализуйте разбор метода, JSON, коды статусов, валидацию
	switch r.Method {
	case http.MethodGet:
		h.getTasks(w)
	case http.MethodPost:
		h.createTask(w, r)
	default:
		respondJSON(w, http.StatusMethodNotAllowed, "Метод не поддерживается")
	}
}

// /tasks/{id} (GET, PUT, DELETE)
func (h *Handler) TaskItem(w http.ResponseWriter, r *http.Request) {
	// TODO: извлечение id, маршрутизация по методу, ошибки
	switch r.Method {
	case http.MethodGet:
		h.getTaskByID(w, r)
	case http.MethodPut:
		h.updateTask(w, r)
	case http.MethodDelete:
		h.deleteTask(w, r)
	default:
		respondJSON(w, http.StatusMethodNotAllowed, "Метод не поддерживается")
	}
}

func (h *Handler) getTasks(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	tasks := h.Store.List()
	respondJSON(w, http.StatusOK, tasks)
}

func (h *Handler) createTask(w http.ResponseWriter, r *http.Request) {
	var t models.Task
	if r.Header.Get("Content-Type") != "application/json" {
		respondJSON(w, http.StatusUnsupportedMediaType, "Требуется Content-Type: application/json")
		return
	}
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		respondJSON(w, http.StatusBadRequest, "Неверный формат данных")
		return
	}
	newTask, err := h.Store.Create(t)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, newTask)
}

func (h *Handler) getTaskByID(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) != 3 {
		respondJSON(w, http.StatusBadRequest, "Неверный путь")
		return
	}
	id, err := strconv.Atoi(parts[2])
	if err != nil {
		respondJSON(w, http.StatusBadRequest, "Некорректный ID")
		return
	}
	task, found := h.Store.Get(id)
	if found {
		respondJSON(w, http.StatusOK, task)
		return
	}
	respondJSON(w, http.StatusNotFound, "Задача не найдена")
}

func (h *Handler) updateTask(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) != 3 {
		respondJSON(w, http.StatusBadRequest, "Неверный путь")
		return
	}
	id, err := strconv.Atoi(parts[2])
	if err != nil {
		respondJSON(w, http.StatusBadRequest, "Некорректный ID")
		return
	}
	var t models.Task
	if r.Header.Get("Content-Type") != "application/json" {
		respondJSON(w, http.StatusUnsupportedMediaType, "Требуется Content-Type: application/json")
		return
	}
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		respondJSON(w, http.StatusBadRequest, "Неверный формат данных")
		return
	}
	taskToUpdate, err := h.Store.Update(id, t)
	if err != nil {
		respondJSON(w, http.StatusNotFound, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, taskToUpdate)
}

func (h *Handler) deleteTask(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) != 3 {
		respondJSON(w, http.StatusBadRequest, "Неверный путь")
		return
	}
	id, err := strconv.Atoi(parts[2])
	if err != nil {
		respondJSON(w, http.StatusBadRequest, "Некорректный ID")
		return
	}
	err = h.Store.Delete(id)
	if err != nil {
		respondJSON(w, http.StatusNotFound, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, fmt.Sprintf("Задача %d удалена", id))
}

func respondJSON(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(response.Response{StatusCode: code, Data: data})
}
