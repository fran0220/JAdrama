package handlers

import (
	"strconv"

	"github.com/drama-generator/backend/application/services"
	"github.com/drama-generator/backend/infrastructure/storage"
	"github.com/drama-generator/backend/pkg/config"
	"github.com/drama-generator/backend/pkg/logger"
	"github.com/drama-generator/backend/pkg/response"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type GridStoryboardHandler struct {
	gridService *services.GridStoryboardService
	taskService *services.TaskService
	log         *logger.Logger
}

func NewGridStoryboardHandler(db *gorm.DB, cfg *config.Config, imageGenService *services.ImageGenerationService, localStorage *storage.LocalStorage, log *logger.Logger) *GridStoryboardHandler {
	return &GridStoryboardHandler{
		gridService: services.NewGridStoryboardService(db, cfg, imageGenService, localStorage, log),
		taskService: services.NewTaskService(db, log),
		log:         log,
	}
}

// GenerateGridStoryboards POST /episodes/:episode_id/grid-storyboards
func (h *GridStoryboardHandler) GenerateGridStoryboards(c *gin.Context) {
	episodeID := c.Param("episode_id")
	var req struct {
		Model string `json:"model"`
	}
	c.ShouldBindJSON(&req)

	taskID, err := h.gridService.GenerateGridStoryboards(episodeID, req.Model)
	if err != nil {
		h.log.Errorw("生成九宫格分镜失败", "error", err, "episode_id", episodeID)
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"task_id": taskID,
		"status":  "pending",
		"message": "九宫格分镜生成任务已创建",
	})
}

// GetGridGroups GET /episodes/:episode_id/grid-groups
func (h *GridStoryboardHandler) GetGridGroups(c *gin.Context) {
	episodeID := c.Param("episode_id")

	groups, err := h.gridService.GetGridGroups(episodeID)
	if err != nil {
		h.log.Errorw("获取九宫格分组失败", "error", err, "episode_id", episodeID)
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"grid_groups": groups,
		"total":       len(groups),
	})
}

// GenerateGridImage POST /grid-groups/:group_id/generate-image
func (h *GridStoryboardHandler) GenerateGridImage(c *gin.Context) {
	groupIDStr := c.Param("group_id")
	groupID, err := strconv.ParseUint(groupIDStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "无效的分组ID")
		return
	}

	taskID, err := h.gridService.GenerateGridImage(uint(groupID))
	if err != nil {
		h.log.Errorw("生成九宫格图片失败", "error", err, "group_id", groupID)
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"task_id": taskID,
		"status":  "pending",
		"message": "九宫格图片生成任务已创建",
	})
}

// SplitGridImage POST /grid-groups/:group_id/split
func (h *GridStoryboardHandler) SplitGridImage(c *gin.Context) {
	groupIDStr := c.Param("group_id")
	groupID, err := strconv.ParseUint(groupIDStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "无效的分组ID")
		return
	}

	paths, err := h.gridService.SplitGridImage(uint(groupID))
	if err != nil {
		h.log.Errorw("切割九宫格图片失败", "error", err, "group_id", groupID)
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"paths": paths,
		"count": len(paths),
	})
}

// BatchGenerateGridImages POST /episodes/:episode_id/grid-images/batch
func (h *GridStoryboardHandler) BatchGenerateGridImages(c *gin.Context) {
	episodeID := c.Param("episode_id")

	taskID, err := h.gridService.BatchGenerateGridImages(episodeID)
	if err != nil {
		h.log.Errorw("批量生成九宫格图片失败", "error", err, "episode_id", episodeID)
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"task_id": taskID,
		"status":  "pending",
		"message": "批量九宫格图片生成任务已创建",
	})
}

// BatchGenerateVideos POST /episodes/:episode_id/grid-videos/batch
func (h *GridStoryboardHandler) BatchGenerateVideos(c *gin.Context) {
	episodeID := c.Param("episode_id")

	taskID, err := h.gridService.BatchGenerateVideos(episodeID)
	if err != nil {
		h.log.Errorw("批量生成视频失败", "error", err, "episode_id", episodeID)
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"task_id": taskID,
		"status":  "pending",
		"message": "批量视频生成任务已创建",
	})
}

// OneClickGenerate POST /episodes/:episode_id/one-click
func (h *GridStoryboardHandler) OneClickGenerate(c *gin.Context) {
	episodeID := c.Param("episode_id")
	var req struct {
		Model string `json:"model"`
	}
	c.ShouldBindJSON(&req)

	taskID, err := h.gridService.OneClickGenerate(episodeID, req.Model)
	if err != nil {
		h.log.Errorw("一键生成失败", "error", err, "episode_id", episodeID)
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"task_id": taskID,
		"status":  "pending",
		"message": "一键全流程生成任务已创建",
	})
}
