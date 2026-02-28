package memory

import (
	"errors"
	"slices"
	"tasks-api/internal/models"
)

type Memory struct {
	tasks []models.Task
}

func New(tasks []models.Task) *Memory {
	return &Memory{tasks: tasks}
}

func (m *Memory) List() []models.Task {
	return m.tasks
}

func (m *Memory) Create(task models.Task) (models.Task, error) {
	if task.Title == "" {
		return models.Task{}, errors.New("Название задачи обязательно")
	}
	task.ID = len(m.tasks) + 1
	m.tasks = append(m.tasks, task)
	return task, nil
}

func (m *Memory) Get(id int) (models.Task, bool) {
	for _, task := range m.tasks {
		if task.ID == id {
			return task, true
		}
	}
	return models.Task{}, false
}

func (m *Memory) Update(id int, task models.Task) (models.Task, error) {
	_, found := m.Get(id)
	if !found {
		return models.Task{}, errors.New("Задача не найдена")
	}
	taskToUpdate := m.tasks[id-1]
	if task.Title != "" {
		taskToUpdate.Title = task.Title
	}
	if task.Done != nil {
		taskToUpdate.Done = task.Done
	}
	return taskToUpdate, nil
}

func (m *Memory) Delete(id int) error {
	_, found := m.Get(id)
	if !found {
		return errors.New("Задача не найдена")
	}
	deleteIndex := 0
	for i, task := range m.tasks {
		if task.ID == id {
			deleteIndex = i
			break
		}
	}
	m.tasks = slices.Delete(m.tasks, deleteIndex, deleteIndex + 1)
	return nil
}
