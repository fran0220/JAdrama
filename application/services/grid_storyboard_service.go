package services

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	models "github.com/drama-generator/backend/domain/models"
	"github.com/drama-generator/backend/infrastructure/storage"
	"github.com/drama-generator/backend/pkg/ai"
	"github.com/drama-generator/backend/pkg/config"
	"github.com/drama-generator/backend/pkg/logger"
	"github.com/drama-generator/backend/pkg/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GridStoryboardService 九宫格分镜核心服务
type GridStoryboardService struct {
	db              *gorm.DB
	aiService       *AIService
	imageGenService *ImageGenerationService
	taskService     *TaskService
	localStorage    *storage.LocalStorage
	log             *logger.Logger
	config          *config.Config
}

func NewGridStoryboardService(
	db *gorm.DB,
	cfg *config.Config,
	imageGenService *ImageGenerationService,
	localStorage *storage.LocalStorage,
	log *logger.Logger,
) *GridStoryboardService {
	return &GridStoryboardService{
		db:              db,
		aiService:       NewAIService(db, log),
		imageGenService: imageGenService,
		taskService:     NewTaskService(db, log),
		localStorage:    localStorage,
		log:             log,
		config:          cfg,
	}
}

// ==================== AI 输出结构 ====================

// GridGroupAIOutput AI 返回的九宫格分组结构
type GridGroupAIOutput struct {
	GroupNumber      int              `json:"group_number"`
	SceneDescription string           `json:"scene_description"`
	Shots            []GridShotOutput `json:"shots"`
}

// GridShotOutput AI 返回的单个镜头结构
type GridShotOutput struct {
	Index       int    `json:"index"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Action      string `json:"action"`
	Dialogue    string `json:"dialogue"`
	Duration    int    `json:"duration"`
	Characters  []uint `json:"characters"`
}

// GridStoryboardAIResult AI 完整返回结果
type GridStoryboardAIResult struct {
	GridGroups []GridGroupAIOutput `json:"grid_groups"`
}

// ==================== 核心方法 ====================

// GenerateGridStoryboards 生成九宫格分镜（异步）
func (s *GridStoryboardService) GenerateGridStoryboards(episodeID string, model string) (string, error) {
	// 获取剧集信息
	var episode struct {
		ID            string
		ScriptContent *string
		Description   *string
		DramaID       string
	}
	if err := s.db.Table("episodes").
		Select("episodes.id, episodes.script_content, episodes.description, episodes.drama_id").
		Where("episodes.id = ?", episodeID).
		First(&episode).Error; err != nil {
		return "", fmt.Errorf("剧集不存在或无权限访问")
	}

	// 获取剧本内容
	var scriptContent string
	if episode.ScriptContent != nil && *episode.ScriptContent != "" {
		scriptContent = *episode.ScriptContent
	} else if episode.Description != nil && *episode.Description != "" {
		scriptContent = *episode.Description
	} else {
		return "", fmt.Errorf("剧本内容为空，请先生成剧集内容")
	}

	// 获取角色列表
	var characters []models.Character
	if err := s.db.Where("drama_id = ?", episode.DramaID).Order("name ASC").Find(&characters).Error; err != nil {
		return "", fmt.Errorf("获取角色列表失败: %w", err)
	}

	characterList := "无角色"
	if len(characters) > 0 {
		var charInfoList []string
		for _, char := range characters {
			charInfoList = append(charInfoList, fmt.Sprintf(`{"id": %d, "name": "%s"}`, char.ID, char.Name))
		}
		characterList = fmt.Sprintf("[%s]", strings.Join(charInfoList, ", "))
	}

	// 构建九宫格分镜提示词（精简版 ~80行）
	prompt := s.buildGridPrompt(scriptContent, characterList)

	// 创建异步任务
	task, err := s.taskService.CreateTask("grid_storyboard_generation", episodeID)
	if err != nil {
		return "", fmt.Errorf("创建任务失败: %w", err)
	}

	s.log.Infow("开始生成九宫格分镜",
		"task_id", task.ID,
		"episode_id", episodeID,
		"script_length", len(scriptContent),
		"character_count", len(characters))

	go s.processGridStoryboardGeneration(task.ID, episodeID, model, prompt)

	return task.ID, nil
}

// buildGridPrompt 构建精简的九宫格分镜提示词
func (s *GridStoryboardService) buildGridPrompt(scriptContent, characterList string) string {
	return fmt.Sprintf(`你是一位专业的电影分镜师。请将以下剧本按照"九宫格"方式拆解为分镜组。

【核心规则】
1. 每组包含 9 个连续镜头，发生在同一场景/时间轴内
2. 9 个镜头必须有前后承接关系（动作/视线/情绪推进）
3. 自然覆盖远景、中景、近景、特写等景别
4. 最后一组允许不满 9 个
5. 必须100%%完整拆解整个剧本，不得省略任何剧情

【每个镜头只需要】
- title: 3-5字标题
- description: 完整的镜头描述（含场景/人物/光线/氛围，30-50字）
- action: 人物动作（15-25字）
- dialogue: 对话内容（从原文提取，无对话则空字符串）
- duration: 时长 4-12 秒
- characters: 涉及角色ID数组

【时长估算规则】
- 纯对话（无动作）：4-6秒
- 纯动作（无对话）：5-7秒
- 对话+动作混合：6-10秒
- 复杂动作/环境展示：8-12秒

【对话格式】
- 有对话：角色名："台词内容"
- 独白：（独白）内容
- 旁白：（旁白）内容
- 无对话：""

【角色要求】
- characters字段必须使用以下角色列表中的id（数字）
- 本剧可用角色：%s

【输出格式】严格按照以下JSON格式：
{
  "grid_groups": [
    {
      "group_number": 1,
      "scene_description": "夜晚废弃仓库，月光透过破窗洒落，空气中弥漫着潮湿和铁锈的气息",
      "shots": [
        {
          "index": 0,
          "title": "噩梦惊醒",
          "description": "深夜仓库内，月光斜射入室，陈峥猛然从破旧行军床上坐起，冷汗浸湿衣领，周围锈蚀货架林立",
          "action": "陈峥双手撑床猛然坐起，额头冷汗密布，胸口剧烈起伏，眼神惊恐地扫视四周",
          "dialogue": "（独白）又是那个梦...",
          "duration": 6,
          "characters": [159]
        },
        ...共9个
      ]
    },
    {
      "group_number": 2,
      "scene_description": "...",
      "shots": [...]
    }
  ]
}

【特别要求】
- 必须100%%完整拆解整个剧本
- 每个对话、动作、场景转换都要有对应镜头
- 宁可镜头多也不要遗漏剧情
- description 字段要详细到可以直接用于AI生图（30-50字）
- scene_description 是该组9个镜头的统一场景描述，用于生成九宫格图

【剧本原文】
%s`, characterList, scriptContent)
}

// processGridStoryboardGeneration 后台处理九宫格分镜生成
func (s *GridStoryboardService) processGridStoryboardGeneration(taskID, episodeID, model, prompt string) {
	s.taskService.UpdateTaskStatus(taskID, "processing", 10, "开始生成九宫格分镜...")

	// 调用 AI 生成
	var text string
	var err error
	if model != "" {
		client, getErr := s.aiService.GetAIClientForModel("text", model)
		if getErr != nil {
			s.log.Warnw("指定模型获取失败，使用默认模型", "model", model, "error", getErr)
			text, err = s.aiService.GenerateText(prompt, "", ai.WithMaxTokens(32000))
		} else {
			text, err = client.GenerateText(prompt, "", ai.WithMaxTokens(32000))
		}
	} else {
		text, err = s.aiService.GenerateText(prompt, "", ai.WithMaxTokens(32000))
	}

	if err != nil {
		s.log.Errorw("AI生成九宫格分镜失败", "error", err, "task_id", taskID)
		s.taskService.UpdateTaskError(taskID, fmt.Errorf("生成分镜失败: %w", err))
		return
	}

	s.taskService.UpdateTaskStatus(taskID, "processing", 50, "分镜生成完成，正在解析结果...")

	// 解析 AI 返回的 JSON
	var result GridStoryboardAIResult
	if err := utils.SafeParseAIJSON(text, &result); err != nil {
		s.log.Errorw("解析九宫格分镜JSON失败", "error", err, "task_id", taskID)
		s.taskService.UpdateTaskError(taskID, fmt.Errorf("解析分镜结果失败: %w", err))
		return
	}

	if len(result.GridGroups) == 0 {
		s.taskService.UpdateTaskError(taskID, fmt.Errorf("AI返回的分镜组数量为0"))
		return
	}

	s.taskService.UpdateTaskStatus(taskID, "processing", 70, "正在保存分镜数据...")

	// 保存到数据库
	totalDuration, err := s.saveGridStoryboards(episodeID, result.GridGroups)
	if err != nil {
		s.log.Errorw("保存九宫格分镜失败", "error", err, "task_id", taskID)
		s.taskService.UpdateTaskError(taskID, fmt.Errorf("保存分镜失败: %w", err))
		return
	}

	// 更新剧集时长
	epID, _ := strconv.ParseUint(episodeID, 10, 32)
	durationMinutes := (totalDuration + 59) / 60
	s.db.Model(&models.Episode{}).Where("id = ?", uint(epID)).Update("duration", durationMinutes)

	// 统计信息
	totalShots := 0
	for _, g := range result.GridGroups {
		totalShots += len(g.Shots)
	}

	resultData := gin.H{
		"grid_groups":      result.GridGroups,
		"total_groups":     len(result.GridGroups),
		"total_shots":      totalShots,
		"total_duration":   totalDuration,
		"duration_minutes": durationMinutes,
	}
	s.taskService.UpdateTaskResult(taskID, resultData)

	s.log.Infow("九宫格分镜生成完成",
		"task_id", taskID,
		"episode_id", episodeID,
		"groups", len(result.GridGroups),
		"total_shots", totalShots,
		"total_duration", totalDuration)
}

// saveGridStoryboards 保存九宫格分镜到数据库
func (s *GridStoryboardService) saveGridStoryboards(episodeID string, groups []GridGroupAIOutput) (int, error) {
	epID, err := strconv.ParseUint(episodeID, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("无效的章节ID: %s", episodeID)
	}

	totalDuration := 0
	shotNumber := 1

	return totalDuration, s.db.Transaction(func(tx *gorm.DB) error {
		// 验证章节存在
		var episode models.Episode
		if err := tx.First(&episode, epID).Error; err != nil {
			return fmt.Errorf("章节不存在: %s", episodeID)
		}

		// 删除旧的 GridGroup 和关联 Storyboard
		var oldGroupIDs []uint
		tx.Model(&models.GridGroup{}).Where("episode_id = ?", uint(epID)).Pluck("id", &oldGroupIDs)
		if len(oldGroupIDs) > 0 {
			// 清理旧 storyboard 的关联
			var storyboardIDs []uint
			tx.Model(&models.Storyboard{}).Where("grid_group_id IN ?", oldGroupIDs).Pluck("id", &storyboardIDs)
			if len(storyboardIDs) > 0 {
				tx.Model(&models.ImageGeneration{}).Where("storyboard_id IN ?", storyboardIDs).Update("storyboard_id", nil)
			}
			tx.Where("grid_group_id IN ?", oldGroupIDs).Delete(&models.Storyboard{})
			tx.Where("episode_id = ?", uint(epID)).Delete(&models.GridGroup{})
		}

		// 同时删除不属于任何 GridGroup 的旧 Storyboard
		var remainingIDs []uint
		tx.Model(&models.Storyboard{}).Where("episode_id = ? AND grid_group_id IS NULL", uint(epID)).Pluck("id", &remainingIDs)
		if len(remainingIDs) > 0 {
			tx.Model(&models.ImageGeneration{}).Where("storyboard_id IN ?", remainingIDs).Update("storyboard_id", nil)
			tx.Where("episode_id = ? AND grid_group_id IS NULL", uint(epID)).Delete(&models.Storyboard{})
		}

		// 创建新的 GridGroup 和 Storyboard
		for _, group := range groups {
			sceneDesc := group.SceneDescription
			gridGroup := models.GridGroup{
				EpisodeID:        uint(epID),
				GroupNumber:      group.GroupNumber,
				SceneDescription: &sceneDesc,
				ShotCount:        len(group.Shots),
				Status:           "pending",
			}

			if err := tx.Create(&gridGroup).Error; err != nil {
				return fmt.Errorf("创建GridGroup失败: %w", err)
			}

			for _, shot := range group.Shots {
				totalDuration += shot.Duration

				titlePtr := stringPtr(shot.Title)
				descPtr := stringPtr(shot.Description)
				actionPtr := stringPtr(shot.Action)
				var dialoguePtr *string
				if shot.Dialogue != "" {
					dialoguePtr = &shot.Dialogue
				}
				gridIndex := shot.Index

				sb := models.Storyboard{
					EpisodeID:        uint(epID),
					GridGroupID:      &gridGroup.ID,
					GridIndex:        &gridIndex,
					StoryboardNumber: shotNumber,
					Title:            titlePtr,
					Description:      descPtr,
					Action:           actionPtr,
					Dialogue:         dialoguePtr,
					Duration:         shot.Duration,
					Status:           "pending",
				}
				shotNumber++

				if err := tx.Create(&sb).Error; err != nil {
					return fmt.Errorf("创建Storyboard失败: %w", err)
				}

				// 关联角色
				if len(shot.Characters) > 0 {
					var chars []models.Character
					if err := tx.Where("id IN ?", shot.Characters).Find(&chars).Error; err == nil && len(chars) > 0 {
						tx.Model(&sb).Association("Characters").Append(chars)
					}
				}
			}
		}

		s.log.Infow("九宫格分镜保存成功",
			"episode_id", episodeID,
			"group_count", len(groups),
			"total_duration", totalDuration)
		return nil
	})
}

// GenerateGridImage 为某组生成九宫格图片
func (s *GridStoryboardService) GenerateGridImage(groupID uint) (string, error) {
	var gridGroup models.GridGroup
	if err := s.db.Preload("Storyboards", func(db *gorm.DB) *gorm.DB {
		return db.Order("grid_index ASC")
	}).Preload("Storyboards.Characters").First(&gridGroup, groupID).Error; err != nil {
		return "", fmt.Errorf("九宫格组不存在: %w", err)
	}

	if len(gridGroup.Storyboards) == 0 {
		return "", fmt.Errorf("该组没有分镜数据")
	}

	// 获取 Episode 所属 Drama
	var episode models.Episode
	if err := s.db.First(&episode, gridGroup.EpisodeID).Error; err != nil {
		return "", fmt.Errorf("剧集不存在")
	}

	// 创建异步任务
	task, err := s.taskService.CreateTask("grid_image_generation", fmt.Sprintf("%d", groupID))
	if err != nil {
		return "", fmt.Errorf("创建任务失败: %w", err)
	}

	go s.processGridImageGeneration(task.ID, &gridGroup, episode.DramaID)

	return task.ID, nil
}

// processGridImageGeneration 后台处理九宫格图片生成
func (s *GridStoryboardService) processGridImageGeneration(taskID string, gridGroup *models.GridGroup, dramaID uint) {
	s.taskService.UpdateTaskStatus(taskID, "processing", 10, "正在构建九宫格图片提示词...")

	// 构建九宫格图片提示词
	sceneDesc := ""
	if gridGroup.SceneDescription != nil {
		sceneDesc = *gridGroup.SceneDescription
	}

	var shotDescriptions []string
	for i, sb := range gridGroup.Storyboards {
		desc := ""
		if sb.Description != nil {
			desc = *sb.Description
		}
		shotDescriptions = append(shotDescriptions, fmt.Sprintf("镜头%02d: %s", i+1, desc))
	}

	prompt := fmt.Sprintf(`根据以下场景描述,生成一张具有凝聚力的3×3网格图像，
包含在同一环境中的%d个不同摄像机镜头，
严格保持人物/物体、服装和光线的一致性，
8K分辨率，16:9画幅，动漫风格。

【场景描述】%s

%s`, len(gridGroup.Storyboards), sceneDesc, strings.Join(shotDescriptions, "\n"))

	s.taskService.UpdateTaskStatus(taskID, "processing", 30, "正在收集角色参考图...")

	// 收集角色参考图
	var referenceImages []string
	characterIDs := make(map[uint]bool)
	for _, sb := range gridGroup.Storyboards {
		for _, char := range sb.Characters {
			if !characterIDs[char.ID] {
				characterIDs[char.ID] = true
				if char.ImageURL != nil && *char.ImageURL != "" {
					referenceImages = append(referenceImages, *char.ImageURL)
				} else if char.LocalPath != nil && *char.LocalPath != "" {
					referenceImages = append(referenceImages, *char.LocalPath)
				}
			}
		}
	}

	s.taskService.UpdateTaskStatus(taskID, "processing", 50, "正在调用AI生成九宫格图片...")

	// 调用图片生成服务
	req := &GenerateImageRequest{
		DramaID:         fmt.Sprintf("%d", dramaID),
		ImageType:       "grid",
		Prompt:          prompt,
		ReferenceImages: referenceImages,
	}

	imageGen, err := s.imageGenService.GenerateImage(req)
	if err != nil {
		s.log.Errorw("九宫格图片生成失败", "error", err, "task_id", taskID, "group_id", gridGroup.ID)
		s.taskService.UpdateTaskError(taskID, fmt.Errorf("图片生成失败: %w", err))
		// 更新 GridGroup 状态
		s.db.Model(gridGroup).Update("status", "failed")
		return
	}

	// 等待图片生成完成（轮询）
	s.waitForImageAndUpdateGrid(taskID, imageGen.ID, gridGroup)
}

// waitForImageAndUpdateGrid 等待图片生成完成并更新GridGroup
func (s *GridStoryboardService) waitForImageAndUpdateGrid(taskID string, imageGenID uint, gridGroup *models.GridGroup) {
	// 轮询检查图片生成状态
	maxAttempts := 120 // 最多等待10分钟
	for i := 0; i < maxAttempts; i++ {
		var imageGen models.ImageGeneration
		if err := s.db.First(&imageGen, imageGenID).Error; err != nil {
			continue
		}

		switch imageGen.Status {
		case models.ImageStatusCompleted:
			// 更新 GridGroup
			updates := map[string]interface{}{
				"status": "generated",
			}
			if imageGen.ImageURL != nil {
				updates["grid_image_url"] = *imageGen.ImageURL
			}
			if imageGen.LocalPath != nil {
				updates["grid_local_path"] = *imageGen.LocalPath
			}
			s.db.Model(gridGroup).Updates(updates)

			resultData := gin.H{
				"group_id":       gridGroup.ID,
				"grid_image_url": imageGen.ImageURL,
				"local_path":     imageGen.LocalPath,
			}
			s.taskService.UpdateTaskResult(taskID, resultData)
			s.log.Infow("九宫格图片生成完成", "task_id", taskID, "group_id", gridGroup.ID)
			return

		case models.ImageStatusFailed:
			s.db.Model(gridGroup).Update("status", "failed")
			s.taskService.UpdateTaskError(taskID, fmt.Errorf("图片生成失败"))
			return
		}

		time.Sleep(5 * time.Second)
	}

	s.db.Model(gridGroup).Update("status", "failed")
	s.taskService.UpdateTaskError(taskID, fmt.Errorf("图片生成超时"))
}

// SplitGridImage 切割九宫格图片
func (s *GridStoryboardService) SplitGridImage(groupID uint) ([]string, error) {
	var gridGroup models.GridGroup
	if err := s.db.Preload("Storyboards", func(db *gorm.DB) *gorm.DB {
		return db.Order("grid_index ASC")
	}).First(&gridGroup, groupID).Error; err != nil {
		return nil, fmt.Errorf("九宫格组不存在")
	}

	if gridGroup.Status != "generated" {
		return nil, fmt.Errorf("九宫格图片尚未生成，请先生成图片")
	}

	// 确定图片路径
	var imagePath string
	if gridGroup.GridLocalPath != nil && *gridGroup.GridLocalPath != "" {
		if filepath.IsAbs(*gridGroup.GridLocalPath) {
			imagePath = *gridGroup.GridLocalPath
		} else if s.localStorage != nil {
			imagePath = s.localStorage.GetAbsolutePath(*gridGroup.GridLocalPath)
		}
	}

	if imagePath == "" {
		return nil, fmt.Errorf("九宫格图片本地路径不存在，无法切割")
	}

	// 检查文件是否存在
	if _, err := os.Stat(imagePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("九宫格图片文件不存在: %s", imagePath)
	}

	// 创建输出目录
	outputDir := filepath.Join(filepath.Dir(imagePath), fmt.Sprintf("grid_%d_splits", groupID))
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("创建输出目录失败: %w", err)
	}

	// 切割图片
	prefix := fmt.Sprintf("group_%d", groupID)
	paths, err := utils.SplitAndSave(imagePath, 3, 3, outputDir, prefix, "jpeg")
	if err != nil {
		return nil, fmt.Errorf("切割图片失败: %w", err)
	}

	// 更新每个 Storyboard 的 ComposedImage
	for i, sb := range gridGroup.Storyboards {
		if i < len(paths) {
			// 转为相对路径
			var relativePath string
			if s.localStorage != nil {
				relativePath, _ = filepath.Rel(s.config.Storage.LocalPath, paths[i])
			} else {
				relativePath = paths[i]
			}
			s.db.Model(&sb).Update("composed_image", relativePath)
		}
	}

	// 更新 GridGroup 状态
	s.db.Model(&gridGroup).Update("status", "split")

	s.log.Infow("九宫格图片切割完成",
		"group_id", groupID,
		"output_count", len(paths))

	return paths, nil
}

// BatchGenerateGridImages 批量生成所有组的九宫格图片
func (s *GridStoryboardService) BatchGenerateGridImages(episodeID string) (string, error) {
	epID, err := strconv.ParseUint(episodeID, 10, 32)
	if err != nil {
		return "", fmt.Errorf("无效的章节ID")
	}

	var groups []models.GridGroup
	if err := s.db.Where("episode_id = ? AND status = 'pending'", uint(epID)).
		Order("group_number ASC").Find(&groups).Error; err != nil {
		return "", fmt.Errorf("获取待生成的分组失败: %w", err)
	}

	if len(groups) == 0 {
		return "", fmt.Errorf("没有待生成的九宫格组")
	}

	task, err := s.taskService.CreateTask("batch_grid_image", episodeID)
	if err != nil {
		return "", fmt.Errorf("创建任务失败: %w", err)
	}

	go s.processBatchGridImages(task.ID, groups)

	return task.ID, nil
}

// processBatchGridImages 后台批量生成九宫格图片
func (s *GridStoryboardService) processBatchGridImages(taskID string, groups []models.GridGroup) {
	total := len(groups)
	completed := 0

	for _, group := range groups {
		s.taskService.UpdateTaskStatus(taskID, "processing",
			int(float64(completed)/float64(total)*100),
			fmt.Sprintf("正在生成第 %d/%d 组九宫格图片...", completed+1, total))

		subTaskID, err := s.GenerateGridImage(group.ID)
		if err != nil {
			s.log.Errorw("批量生成九宫格图片失败",
				"group_id", group.ID,
				"error", err)
			continue
		}

		// 等待子任务完成
		s.waitForTask(subTaskID)
		completed++
	}

	resultData := gin.H{
		"total":     total,
		"completed": completed,
	}
	s.taskService.UpdateTaskResult(taskID, resultData)
}

// BatchGenerateVideos 批量生成视频
func (s *GridStoryboardService) BatchGenerateVideos(episodeID string) (string, error) {
	epID, err := strconv.ParseUint(episodeID, 10, 32)
	if err != nil {
		return "", fmt.Errorf("无效的章节ID")
	}

	// 获取所有有 ComposedImage 的 Storyboard
	var storyboards []models.Storyboard
	if err := s.db.Where("episode_id = ? AND composed_image IS NOT NULL AND composed_image != ''", uint(epID)).
		Order("storyboard_number ASC").Find(&storyboards).Error; err != nil {
		return "", fmt.Errorf("获取分镜失败: %w", err)
	}

	if len(storyboards) == 0 {
		return "", fmt.Errorf("没有可用于生成视频的分镜（请先生成并切割九宫格图片）")
	}

	task, err := s.taskService.CreateTask("batch_grid_video", episodeID)
	if err != nil {
		return "", fmt.Errorf("创建任务失败: %w", err)
	}

	go s.processBatchVideoGeneration(task.ID, episodeID, storyboards)

	return task.ID, nil
}

// processBatchVideoGeneration 后台批量生成视频
func (s *GridStoryboardService) processBatchVideoGeneration(taskID, episodeID string, storyboards []models.Storyboard) {
	total := len(storyboards)
	completed := 0

	// 获取 Drama ID
	var episode models.Episode
	s.db.First(&episode, "id = ?", episodeID)

	for _, sb := range storyboards {
		s.taskService.UpdateTaskStatus(taskID, "processing",
			int(float64(completed)/float64(total)*100),
			fmt.Sprintf("正在生成第 %d/%d 个视频...", completed+1, total))

		// 构建视频提示词
		videoPrompt := s.buildVideoPrompt(&sb)

		// 构建视频生成请求（复用现有的 VideoGenerationService）
		storyboardID := sb.ID
		videoReq := &GenerateVideoRequest{
			StoryboardID:   &storyboardID,
			DramaID:        fmt.Sprintf("%d", episode.DramaID),
			ImageURL:       getString(sb.ComposedImage),
			ImageLocalPath: sb.ComposedImage,
			Prompt:         videoPrompt,
		}

		// 通过 VideoGenerationHandler 或直接调用 VideoGenerationService
		// 这里使用数据库直接创建 VideoGeneration 记录
		videoGen := &models.VideoGeneration{
			StoryboardID: &storyboardID,
			DramaID:      episode.DramaID,
			Prompt:       videoPrompt,
			Status:       "pending",
		}
		if sb.ComposedImage != nil {
			videoGen.ImageURL = sb.ComposedImage
		}

		if err := s.db.Create(videoGen).Error; err != nil {
			s.log.Errorw("创建视频生成记录失败", "storyboard_id", sb.ID, "error", err)
			continue
		}

		_ = videoReq // 备用
		completed++
	}

	resultData := gin.H{
		"total":     total,
		"completed": completed,
	}
	s.taskService.UpdateTaskResult(taskID, resultData)
}

// buildVideoPrompt 为单个分镜构建视频提示词
func (s *GridStoryboardService) buildVideoPrompt(sb *models.Storyboard) string {
	var parts []string

	if sb.Description != nil && *sb.Description != "" {
		parts = append(parts, *sb.Description)
	}
	if sb.Action != nil && *sb.Action != "" {
		parts = append(parts, fmt.Sprintf("Action: %s", *sb.Action))
	}
	if sb.Dialogue != nil && *sb.Dialogue != "" {
		parts = append(parts, fmt.Sprintf("Dialogue: %s", *sb.Dialogue))
	}

	if len(parts) > 0 {
		return strings.Join(parts, ". ")
	}
	return "Anime style video scene"
}

// OneClickGenerate 一键全流程
func (s *GridStoryboardService) OneClickGenerate(episodeID string, model string) (string, error) {
	task, err := s.taskService.CreateTask("one_click_generate", episodeID)
	if err != nil {
		return "", fmt.Errorf("创建任务失败: %w", err)
	}

	go s.processOneClickGenerate(task.ID, episodeID, model)

	return task.ID, nil
}

// processOneClickGenerate 一键全流程后台处理
func (s *GridStoryboardService) processOneClickGenerate(taskID, episodeID, model string) {
	// Step 1: 生成九宫格分镜
	s.taskService.UpdateTaskStatus(taskID, "processing", 5, "步骤1/4: 生成九宫格分镜...")

	subTaskID, err := s.GenerateGridStoryboards(episodeID, model)
	if err != nil {
		s.taskService.UpdateTaskError(taskID, fmt.Errorf("分镜生成失败: %w", err))
		return
	}
	s.waitForTask(subTaskID)

	// 检查子任务是否成功
	subTask, _ := s.taskService.GetTask(subTaskID)
	if subTask != nil && subTask.Status == "failed" {
		s.taskService.UpdateTaskError(taskID, fmt.Errorf("分镜生成失败"))
		return
	}

	// Step 2: 批量生成九宫格图片
	s.taskService.UpdateTaskStatus(taskID, "processing", 30, "步骤2/4: 批量生成九宫格图片...")

	imgTaskID, err := s.BatchGenerateGridImages(episodeID)
	if err != nil {
		s.taskService.UpdateTaskError(taskID, fmt.Errorf("九宫格图片生成失败: %w", err))
		return
	}
	s.waitForTask(imgTaskID)

	// Step 3: 切割所有九宫格图片
	s.taskService.UpdateTaskStatus(taskID, "processing", 60, "步骤3/4: 切割九宫格图片...")

	epID, _ := strconv.ParseUint(episodeID, 10, 32)
	var groups []models.GridGroup
	s.db.Where("episode_id = ? AND status = 'generated'", uint(epID)).Find(&groups)

	for _, group := range groups {
		if _, err := s.SplitGridImage(group.ID); err != nil {
			s.log.Errorw("切割九宫格图片失败", "group_id", group.ID, "error", err)
		}
	}

	// Step 4: 批量生成视频
	s.taskService.UpdateTaskStatus(taskID, "processing", 80, "步骤4/4: 批量生成视频...")

	vidTaskID, err := s.BatchGenerateVideos(episodeID)
	if err != nil {
		s.log.Warnw("批量生成视频失败", "error", err)
	} else {
		s.waitForTask(vidTaskID)
	}

	// 完成
	resultData := gin.H{
		"episode_id": episodeID,
		"status":     "completed",
		"message":    "一键全流程生成完成",
	}
	s.taskService.UpdateTaskResult(taskID, resultData)
}

// waitForTask 等待任务完成
func (s *GridStoryboardService) waitForTask(taskID string) {
	maxAttempts := 360 // 最多等待30分钟
	for i := 0; i < maxAttempts; i++ {
		task, err := s.taskService.GetTask(taskID)
		if err != nil {
			continue
		}
		if task.Status == "completed" || task.Status == "failed" {
			return
		}
		time.Sleep(5 * time.Second)
	}
}

// GetGridGroups 获取某集的所有九宫格组
func (s *GridStoryboardService) GetGridGroups(episodeID string) ([]models.GridGroup, error) {
	epID, err := strconv.ParseUint(episodeID, 10, 32)
	if err != nil {
		return nil, fmt.Errorf("无效的章节ID")
	}

	var groups []models.GridGroup
	if err := s.db.Where("episode_id = ?", uint(epID)).
		Preload("Storyboards", func(db *gorm.DB) *gorm.DB {
			return db.Order("grid_index ASC")
		}).
		Preload("Storyboards.Characters").
		Order("group_number ASC").
		Find(&groups).Error; err != nil {
		return nil, fmt.Errorf("获取九宫格组失败: %w", err)
	}

	return groups, nil
}

// ==================== 辅助方法 ====================

func stringPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// mathCeil 向上取整除法
func mathCeil(a, b int) int {
	return int(math.Ceil(float64(a) / float64(b)))
}

// 确保 math 包被使用
var _ = math.Ceil

// getString 安全地将 *string 转换为 string
func getString(s *string) string {
	if s != nil {
		return *s
	}
	return ""
}
