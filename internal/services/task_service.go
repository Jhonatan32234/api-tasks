package services

import (
	"errors"

	"github.com/Jhonatan32234/api-tasks/internal/models"
	"github.com/Jhonatan32234/api-tasks/internal/repositories"
)

type TaskService struct {
	taskRepo *repositories.TaskRepository
}

func NewTaskService(taskRepo *repositories.TaskRepository) *TaskService {
	return &TaskService{taskRepo: taskRepo}
}

func (s *TaskService) GetTasks(userID uint) ([]models.TaskResponse, error) {
	tasks, err := s.taskRepo.FindAllByUserID(userID)
	if err != nil {
		return nil, err
	}

	responses := make([]models.TaskResponse, len(tasks))
	for i, task := range tasks {
		responses[i] = task.ToResponse()
	}

	return responses, nil
}

func (s *TaskService) CreateTask(userID uint, req models.TaskRequest) (*models.TaskResponse, error) {
	task := &models.Task{
		UserID:      userID,
		Title:       req.Title,
		Description: req.Description,
		IsCompleted: false,
	}

	if req.IsCompleted != nil {
		task.IsCompleted = *req.IsCompleted
	}

	if err := s.taskRepo.Create(task); err != nil {
		return nil, err
	}

	response := task.ToResponse()
	return &response, nil
}

func (s *TaskService) UpdateTask(id uint, userID uint, req models.TaskRequest) (*models.TaskResponse, error) {
	task, err := s.taskRepo.FindByIDAndUserID(id, userID)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, errors.New("task not found")
	}

	task.Title = req.Title
	task.Description = req.Description
	if req.IsCompleted != nil {
		task.IsCompleted = *req.IsCompleted
	}

	if err := s.taskRepo.Update(task); err != nil {
		return nil, err
	}

	response := task.ToResponse()
	return &response, nil
}

func (s *TaskService) DeleteTask(id uint, userID uint) error {
	return s.taskRepo.Delete(id, userID)
}
