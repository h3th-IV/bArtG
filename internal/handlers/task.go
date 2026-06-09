package handlers

import (
	"net/http"
	"time"

	"github.com/bArtG/internal/middleware"
	"github.com/bArtG/internal/models"
	"github.com/bArtG/internal/services"
	"github.com/bArtG/internal/utils"
	"github.com/gin-gonic/gin"
)

type TaskHandler struct {
	task     *services.TaskService
	resident *services.ResidentService
}

func NewTaskHandler(task *services.TaskService, resident *services.ResidentService) *TaskHandler {
	return &TaskHandler{task: task, resident: resident}
}

type createTaskRequest struct {
	ResidentID  string `json:"residentId" binding:"required"`
	AssignedTo  string `json:"assignedTo" binding:"required"`
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	Priority    string `json:"priority"`
	DueAt       string `json:"dueAt" binding:"required"`
}

func (h *TaskHandler) Create(c *gin.Context) {
	var req createTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	residentID, err := parseObjectID(req.ResidentID)
	if err != nil {
		utils.BadRequest(c, "Invalid resident ID")
		return
	}
	assigneeID, err := parseObjectID(req.AssignedTo)
	if err != nil {
		utils.BadRequest(c, "Invalid assignee ID")
		return
	}
	dueAt, err := time.Parse(time.RFC3339, req.DueAt)
	if err != nil {
		utils.BadRequest(c, "Invalid dueAt format")
		return
	}

	facilityID, _ := middleware.GetFacilityID(c)
	actorID, _ := middleware.GetUserID(c)

	priority := req.Priority
	if priority == "" {
		priority = "normal"
	}

	task := &models.Task{
		FacilityID:  facilityID,
		ResidentID:  residentID,
		AssignedTo:  assigneeID,
		Title:       req.Title,
		Description: req.Description,
		Priority:    priority,
		DueAt:       dueAt,
	}

	if err := h.task.Create(c.Request.Context(), task, actorID); err != nil {
		utils.InternalError(c, "Failed to create task")
		return
	}
	utils.Success(c, http.StatusCreated, "Task created", task)
}

func (h *TaskHandler) List(c *gin.Context) {
	facilityID, _ := middleware.GetFacilityID(c)
	userID, _ := middleware.GetUserID(c)
	role := middleware.GetRole(c)

	tasks, err := h.task.List(c.Request.Context(), facilityID, userID, role)
	if err != nil {
		utils.InternalError(c, "Failed to list tasks")
		return
	}
	utils.Success(c, http.StatusOK, "Tasks retrieved", tasks)
}

type updateTaskStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

func (h *TaskHandler) UpdateStatus(c *gin.Context) {
	taskID, err := parseObjectID(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "Invalid task ID")
		return
	}

	var req updateTaskStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	actorID, _ := middleware.GetUserID(c)
	facilityID, _ := middleware.GetFacilityID(c)

	task, err := h.task.UpdateStatus(c.Request.Context(), taskID, req.Status, actorID, facilityID)
	if err != nil {
		utils.InternalError(c, "Failed to update task")
		return
	}
	utils.Success(c, http.StatusOK, "Task updated", task)
}

type assignTaskRequest struct {
	AssignedTo string `json:"assignedTo" binding:"required"`
}

func (h *TaskHandler) Assign(c *gin.Context) {
	taskID, err := parseObjectID(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "Invalid task ID")
		return
	}

	var req assignTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	assigneeID, err := parseObjectID(req.AssignedTo)
	if err != nil {
		utils.BadRequest(c, "Invalid assignee ID")
		return
	}

	actorID, _ := middleware.GetUserID(c)
	facilityID, _ := middleware.GetFacilityID(c)

	task, err := h.task.Assign(c.Request.Context(), taskID, assigneeID, actorID, facilityID)
	if err != nil {
		utils.InternalError(c, "Failed to assign task")
		return
	}
	utils.Success(c, http.StatusOK, "Task assigned", task)
}
