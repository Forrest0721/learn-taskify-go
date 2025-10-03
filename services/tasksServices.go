package services

import (
	"errors"
	"log"

	"github.com/KarlMathuthu/taskify-go/database"
	"github.com/KarlMathuthu/taskify-go/models"
	"gorm.io/gorm"
)

// Get all tasks
func GetAllTasksDB() ([]models.Task, error) {
	var tasks []models.Task
	
	result := database.DB.Order("created_at DESC").Find(&tasks)
	if result.Error != nil {
		log.Printf("Error querying tasks: %v", result.Error)
		return nil, result.Error
	}

	return tasks, nil
}

// Add task
func AddTaskToDB(task models.Task) (string, error) {
	result := database.DB.Create(&task)
	if result.Error != nil {
		log.Printf("Error inserting task: %v", result.Error)
		return "", result.Error
	}

	return task.TaskId, nil
}

// Find task by ID
func FindTaskDB(id string) (*models.Task, error) {
	var task models.Task
	
	result := database.DB.Where("task_id = ?", id).First(&task)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("task not found")
		}
		log.Printf("Error finding task: %v", result.Error)
		return nil, result.Error
	}

	return &task, nil
}

// Delete task
func DeleteTaskDB(id string) (int64, error) {
	result := database.DB.Where("task_id = ?", id).Delete(&models.Task{})
	if result.Error != nil {
		log.Printf("Error deleting task: %v", result.Error)
		return 0, result.Error
	}

	if result.RowsAffected == 0 {
		return 0, errors.New("task not found")
	}

	return result.RowsAffected, nil
}

// Update task
func UpdateTaskDB(id string, updatedTask models.Task) (int64, error) {
	result := database.DB.Model(&models.Task{}).Where("task_id = ?", id).Updates(map[string]interface{}{
		"title":       updatedTask.Title,
		"description": updatedTask.Description,
	})
	
	if result.Error != nil {
		log.Printf("Error updating task: %v", result.Error)
		return 0, result.Error
	}

	if result.RowsAffected == 0 {
		return 0, errors.New("task not found")
	}

	return result.RowsAffected, nil
}

// Toggle isDone field
func UpdateTaskDone(id string, updatedTask models.Task) (int64, error) {
	result := database.DB.Model(&models.Task{}).Where("task_id = ?", id).Update("is_done", updatedTask.IsDone)
	
	if result.Error != nil {
		log.Printf("Error updating task status: %v", result.Error)
		return 0, result.Error
	}

	if result.RowsAffected == 0 {
		return 0, errors.New("task not found")
	}

	return result.RowsAffected, nil
}
