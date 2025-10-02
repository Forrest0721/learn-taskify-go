package controllers

import (
	"net/http"

	"github.com/KarlMathuthu/taskify-go/models"
	"github.com/KarlMathuthu/taskify-go/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func Welcome(ctx *gin.Context) {
	ctx.Header("Content-Type", "application/json")
	ctx.JSON(http.StatusOK, gin.H{"message": "Hi, Welcome to Taskify!"})
}

// Get tasks
func GetAllTasks(ctx *gin.Context) {
	// Set a custom header
	ctx.Header("Content-Type", "application/json")
	myTasks, err := services.GetAllTasksDB()
	if err != nil {
		response := models.Response{
			Message: err.Error(),
		}
		ctx.JSON(http.StatusInternalServerError, response)
		return
	}
	// Get all tasks from the database.
	ctx.JSON(http.StatusOK, myTasks)
}

// Create task
func AddTask(ctx *gin.Context) {
	// Set a custom header
	ctx.Header("Content-Type", "application/json")
	// Get an instance of Task Model
	var task models.Task
	// Generate a UUID for the task
	task.TaskId = uuid.New().String()

	if err := ctx.BindJSON(&task); err != nil {
		response := models.Response{
			Message: err.Error(),
		}
		ctx.JSON(http.StatusBadRequest, response)
		return
	}
	result, err := services.AddTaskToDB(task)
	if err != nil {
		response := models.Response{
			Message: err.Error(),
		}
		ctx.JSON(http.StatusInternalServerError, response)
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"message": "Task created successfully", "taskId": result})
}

// Get Each Task
func GetEachTask(ctx *gin.Context) {
	ctx.Header("Content-Type", "application/json")
	taskId := ctx.Param("id")
	task, err := services.FindTaskDB(taskId)
	if err != nil {
		response := models.Response{
			Message: "task Not Found",
		}
		ctx.JSON(http.StatusNotFound, response)
		return
	}
	ctx.JSON(http.StatusOK, task)
}

// Update task
func UpdateTask(ctx *gin.Context) {
	ctx.Header("Content-Type", "application/json")
	// Get task ID from the Params
	taskId := ctx.Param("id")
	var newTask models.Task

	newTask.TaskId = taskId

	if err := ctx.BindJSON(&newTask); err != nil {
		response := models.Response{
			Message: err.Error(),
		}
		ctx.JSON(http.StatusBadRequest, response)
		return
	}
	result, err := services.UpdateTaskDB(taskId, newTask)

	if err != nil {
		response := models.Response{
			Message: err.Error(),
		}
		ctx.JSON(http.StatusBadRequest, response)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Task updated successfully", "rowsAffected": result})
}

// Update is done field
func UpdateIsDoneField(ctx *gin.Context) {
	// set custom headers
	ctx.Header("Content-Type", "application/json")
	taskId := ctx.Param("id")
	var newTask models.Task

	if err := ctx.BindJSON(&newTask); err != nil {
		response := models.Response{
			Message: err.Error(),
		}
		ctx.JSON(http.StatusBadRequest, response)
		return
	}
	result, err := services.UpdateTaskDone(taskId, newTask)
	if err != nil {
		response := models.Response{
			Message: err.Error(),
		}
		ctx.JSON(http.StatusBadRequest, response)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Task status updated successfully", "rowsAffected": result})
}

// Delete task
func DeleteTask(ctx *gin.Context) {
	ctx.Header("Content-Type", "application/json")
	taskId := ctx.Param("id")

	result, err := services.DeleteTaskDB(taskId)

	if err != nil {
		response := models.Response{
			Message: err.Error(),
		}
		ctx.JSON(http.StatusInternalServerError, response)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Task deleted successfully", "rowsAffected": result})
}
