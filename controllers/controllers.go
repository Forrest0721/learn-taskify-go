package controllers

import (
	"context"

	"github.com/KarlMathuthu/taskify-go/models"
	"github.com/KarlMathuthu/taskify-go/services"
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/google/uuid"
)

func Welcome(ctx context.Context, c *app.RequestContext) {
	c.Header("Content-Type", "application/json")
	c.JSON(consts.StatusOK, map[string]interface{}{"message": "Hi, Welcome to Taskify!"})
}

// Get tasks
func GetAllTasks(ctx context.Context, c *app.RequestContext) {
	// Set a custom header
	c.Header("Content-Type", "application/json")
	myTasks, err := services.GetAllTasksDB()
	if err != nil {
		response := models.Response{
			Message: err.Error(),
		}
		c.JSON(consts.StatusInternalServerError, response)
		return
	}
	// Get all tasks from the database.
	c.JSON(consts.StatusOK, myTasks)
}

// Create task
func AddTask(ctx context.Context, c *app.RequestContext) {
	// Set a custom header
	c.Header("Content-Type", "application/json")
	// Get an instance of Task Model
	var task models.Task
	// Generate a UUID for the task
	task.TaskId = uuid.New().String()

	if err := c.BindJSON(&task); err != nil {
		response := models.Response{
			Message: err.Error(),
		}
		c.JSON(consts.StatusBadRequest, response)
		return
	}
	result, err := services.AddTaskToDB(task)
	if err != nil {
		response := models.Response{
			Message: err.Error(),
		}
		c.JSON(consts.StatusInternalServerError, response)
		return
	}

	c.JSON(consts.StatusCreated, map[string]interface{}{"message": "Task created successfully", "taskId": result})
}

// Get Each Task
func GetEachTask(ctx context.Context, c *app.RequestContext) {
	c.Header("Content-Type", "application/json")
	taskId := c.Param("id")
	task, err := services.FindTaskDB(taskId)
	if err != nil {
		response := models.Response{
			Message: "task Not Found",
		}
		c.JSON(consts.StatusNotFound, response)
		return
	}
	c.JSON(consts.StatusOK, task)
}

// Update task
func UpdateTask(ctx context.Context, c *app.RequestContext) {
	c.Header("Content-Type", "application/json")
	// Get task ID from the Params
	taskId := c.Param("id")
	var newTask models.Task

	newTask.TaskId = taskId

	if err := c.BindJSON(&newTask); err != nil {
		response := models.Response{
			Message: err.Error(),
		}
		c.JSON(consts.StatusBadRequest, response)
		return
	}
	result, err := services.UpdateTaskDB(taskId, newTask)

	if err != nil {
		response := models.Response{
			Message: err.Error(),
		}
		c.JSON(consts.StatusBadRequest, response)
		return
	}

	c.JSON(consts.StatusOK, map[string]interface{}{"message": "Task updated successfully", "rowsAffected": result})
}

// Update is done field
func UpdateIsDoneField(ctx context.Context, c *app.RequestContext) {
	// set custom headers
	c.Header("Content-Type", "application/json")
	taskId := c.Param("id")
	var newTask models.Task

	if err := c.BindJSON(&newTask); err != nil {
		response := models.Response{
			Message: err.Error(),
		}
		c.JSON(consts.StatusBadRequest, response)
		return
	}
	result, err := services.UpdateTaskDone(taskId, newTask)
	if err != nil {
		response := models.Response{
			Message: err.Error(),
		}
		c.JSON(consts.StatusBadRequest, response)
		return
	}
	c.JSON(consts.StatusOK, map[string]interface{}{"message": "Task status updated successfully", "rowsAffected": result})
}

// Delete task
func DeleteTask(ctx context.Context, c *app.RequestContext) {
	c.Header("Content-Type", "application/json")
	taskId := c.Param("id")

	result, err := services.DeleteTaskDB(taskId)

	if err != nil {
		response := models.Response{
			Message: err.Error(),
		}
		c.JSON(consts.StatusInternalServerError, response)
		return
	}
	c.JSON(consts.StatusOK, map[string]interface{}{"message": "Task deleted successfully", "rowsAffected": result})
}
