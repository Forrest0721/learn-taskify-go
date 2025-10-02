package services

import (
	"database/sql"
	"errors"
	"log"

	"github.com/KarlMathuthu/taskify-go/database"
	"github.com/KarlMathuthu/taskify-go/models"
)

// Get all tasks
func GetAllTasksDB() ([]models.Task, error) {
	query := `SELECT id, task_id, title, description, is_done, created_at, updated_at FROM tasks ORDER BY created_at DESC`

	rows, err := database.DB.Query(query)
	if err != nil {
		log.Printf("Error querying tasks: %v", err)
		return nil, err
	}
	defer rows.Close()

	var tasks []models.Task
	for rows.Next() {
		var task models.Task
		err := rows.Scan(&task.ID, &task.TaskId, &task.Title, &task.Description, &task.IsDone, &task.CreatedAt, &task.UpdatedAt)
		if err != nil {
			log.Printf("Error scanning task: %v", err)
			continue
		}
		tasks = append(tasks, task)
	}

	if err = rows.Err(); err != nil {
		log.Printf("Error iterating tasks: %v", err)
		return nil, err
	}

	return tasks, nil
}

// Add task
func AddTaskToDB(task models.Task) (string, error) {
	query := `INSERT INTO tasks (task_id, title, description, is_done) VALUES ($1, $2, $3, $4) RETURNING task_id`

	var taskId string
	err := database.DB.QueryRow(query, task.TaskId, task.Title, task.Description, task.IsDone).Scan(&taskId)
	if err != nil {
		log.Printf("Error inserting task: %v", err)
		return "", err
	}

	return taskId, nil
}

// Find task by ID
func FindTaskDB(id string) (*models.Task, error) {
	query := `SELECT id, task_id, title, description, is_done, created_at, updated_at FROM tasks WHERE task_id = $1`

	var task models.Task
	err := database.DB.QueryRow(query, id).Scan(
		&task.ID,
		&task.TaskId,
		&task.Title,
		&task.Description,
		&task.IsDone,
		&task.CreatedAt,
		&task.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, errors.New("task not found")
	}
	if err != nil {
		log.Printf("Error finding task: %v", err)
		return nil, err
	}

	return &task, nil
}

// Delete task
func DeleteTaskDB(id string) (int64, error) {
	query := `DELETE FROM tasks WHERE task_id = $1`

	result, err := database.DB.Exec(query, id)
	if err != nil {
		log.Printf("Error deleting task: %v", err)
		return 0, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Printf("Error getting rows affected: %v", err)
		return 0, err
	}

	if rowsAffected == 0 {
		return 0, errors.New("task not found")
	}

	return rowsAffected, nil
}

// Update task
func UpdateTaskDB(id string, updatedTask models.Task) (int64, error) {
	query := `UPDATE tasks SET title = $1, description = $2, updated_at = CURRENT_TIMESTAMP WHERE task_id = $3`

	result, err := database.DB.Exec(query, updatedTask.Title, updatedTask.Description, id)
	if err != nil {
		log.Printf("Error updating task: %v", err)
		return 0, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Printf("Error getting rows affected: %v", err)
		return 0, err
	}

	if rowsAffected == 0 {
		return 0, errors.New("task not found")
	}

	return rowsAffected, nil
}

// Toggle isDone field
func UpdateTaskDone(id string, updatedTask models.Task) (int64, error) {
	query := `UPDATE tasks SET is_done = $1, updated_at = CURRENT_TIMESTAMP WHERE task_id = $2`

	result, err := database.DB.Exec(query, updatedTask.IsDone, id)
	if err != nil {
		log.Printf("Error updating task status: %v", err)
		return 0, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Printf("Error getting rows affected: %v", err)
		return 0, err
	}

	if rowsAffected == 0 {
		return 0, errors.New("task not found")
	}

	return rowsAffected, nil
}
