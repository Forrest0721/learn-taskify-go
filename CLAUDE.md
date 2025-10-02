# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Taskify is a beginner-friendly REST API task manager built with Go, using the Gin web framework and MongoDB for data persistence. The application follows a clean layered architecture separating routing, controllers, services, and database logic.

## Development Commands

### Running the Application
```bash
go run main.go
```
Default server runs on port 8080 (configurable via `PORT` environment variable).

### Building
```bash
go build
```

### Installing Dependencies
```bash
go mod download
```

### Environment Variables
- `PORT`: Server port (default: 8080)
- `DBURL`: MongoDB connection string (default: mongodb://localhost:27017)

## Architecture

### Layered Structure
The codebase follows a clear separation of concerns:

1. **main.go**: Entry point that initializes MongoDB in `init()` function, sets up Gin router, and starts the server
2. **routers/**: Defines API routes under `/api/` prefix
3. **controllers/**: HTTP handlers that process requests and return responses
4. **services/**: Business logic and database operations
5. **models/**: Data structures (Task, Response)
6. **database/**: MongoDB connection management

### Data Flow
- Request → Router → Controller → Service → Database
- Database → Service → Controller → Response

### MongoDB Integration
- Database connection is initialized in `init()` function before `main()` runs
- Global `MongoCollection` variable in `database` package provides access to the "tasks" collection in "taskify" database
- Services layer handles all MongoDB operations using the mongo-driver

### Task Model
Tasks have the following fields:
- `ID`: MongoDB ObjectID (internal)
- `TaskId`: String version of ObjectID (exposed in JSON as "id")
- `Title`: Task title
- `Description`: Task description
- `IsDone`: Boolean completion status

## API Endpoints

All endpoints are prefixed with `/api/`:

- `GET /api/` - Welcome message
- `GET /api/tasks/` - Get all tasks
- `POST /api/tasks/` - Create new task
- `GET /api/tasks/:id` - Get specific task
- `PUT /api/tasks/:id` - Update task (title and description)
- `PATCH /api/tasks/:id` - Toggle isDone status
- `DELETE /api/tasks/:id` - Delete task

## Key Implementation Details

### Task ID Generation
- New tasks generate `ID` using `primitive.NewObjectID()`
- `TaskId` is set to the hex string representation of `ID` in controllers/controllers.go:36
- All queries use `TaskId` (string), not the MongoDB ObjectID

### Database Queries
- Services use `bson.M{"id": id}` to filter by the string `TaskId` field
- The MongoDB `_id` field is only used internally for document identification
