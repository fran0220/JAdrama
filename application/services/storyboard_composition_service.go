package services

import (
	"fmt"

	models "github.com/drama-generator/backend/domain/models"
	"github.com/drama-generator/backend/pkg/logger"
	"gorm.io/gorm"
)

type StoryboardCompositionService struct {
	db       *gorm.DB
	log      *logger.Logger
	imageGen *ImageGenerationService
}

func NewStoryboardCompositionService(db *gorm.DB, log *logger.Logger, imageGen *ImageGenerationService) *StoryboardCompositionService {
	return &StoryboardCompositionService{
		db:       db,
		log:      log,
		imageGen: imageGen,
	}
}

type GenerateSceneImageRequest struct {
	SceneID uint   `json:"scene_id"`
	Prompt  string `json:"prompt"`
	Model   string `json:"model"`
}

func (s *StoryboardCompositionService) GenerateSceneImage(req *GenerateSceneImageRequest) (*models.ImageGeneration, error) {
	// 获取场景并验证权限
	var scene models.Scene
	err := s.db.Where("id = ?", req.SceneID).First(&scene).Error
	if err != nil {
		return nil, fmt.Errorf("scene not found")
	}

	// 验证权限：通过DramaID查询Drama
	var drama models.Drama
	if err := s.db.Where("id = ? ", scene.DramaID).First(&drama).Error; err != nil {
		return nil, fmt.Errorf("unauthorized")
	}

	// 构建场景图片生成提示词
	prompt := req.Prompt
	if prompt == "" {
		// 使用场景的Prompt字段
		prompt = scene.Prompt
		if prompt == "" {
			// 如果Prompt为空，使用Location和Time构建
			prompt = fmt.Sprintf("%s场景，%s", scene.Location, scene.Time)
		}
		s.log.Infow("Using scene prompt", "scene_id", req.SceneID, "prompt", prompt)
	}

	// 使用imageGen服务直接生成
	if s.imageGen != nil {
		genReq := &GenerateImageRequest{
			SceneID:   &req.SceneID,
			DramaID:   fmt.Sprintf("%d", scene.DramaID),
			ImageType: string(models.ImageTypeScene),
			Prompt:    prompt,
			Model:     req.Model,   // 使用用户指定的模型
			Size:      "2560x1440", // 3,686,400像素，满足doubao模型最低要求（16:9比例）
			Quality:   "standard",
		}
		imageGen, err := s.imageGen.GenerateImage(genReq)
		if err != nil {
			return nil, fmt.Errorf("failed to generate image: %w", err)
		}

		// 更新场景的image_url
		if imageGen.ImageURL != nil {
			scene.ImageURL = imageGen.ImageURL
			scene.Status = "generated"
			if err := s.db.Save(&scene).Error; err != nil {
				s.log.Errorw("Failed to update scene image url", "error", err)
			}
		}

		s.log.Infow("Scene image generation created", "scene_id", req.SceneID, "image_gen_id", imageGen.ID)
		return imageGen, nil
	}

	return nil, fmt.Errorf("image generation service not available")
}

type UpdateScenePromptRequest struct {
	Prompt string `json:"prompt"`
}

func (s *StoryboardCompositionService) UpdateScenePrompt(sceneID string, req *UpdateScenePromptRequest) error {
	var scene models.Scene
	if err := s.db.Where("id = ?", sceneID).First(&scene).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("scene not found")
		}
		return fmt.Errorf("failed to find scene: %w", err)
	}

	scene.Prompt = req.Prompt
	if err := s.db.Save(&scene).Error; err != nil {
		return fmt.Errorf("failed to update scene prompt: %w", err)
	}

	s.log.Infow("Scene prompt updated", "scene_id", sceneID, "prompt", req.Prompt)
	return nil
}

type UpdateSceneInfoRequest struct {
	Location    *string `json:"location"`
	Time        *string `json:"time"`
	Prompt      *string `json:"prompt"`
	Description *string `json:"description"`
	ImageURL    *string `json:"image_url"`
	LocalPath   *string `json:"local_path"`
}

func (s *StoryboardCompositionService) UpdateSceneInfo(sceneID string, req *UpdateSceneInfoRequest) error {
	var scene models.Scene
	if err := s.db.Where("id = ?", sceneID).First(&scene).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("scene not found")
		}
		return fmt.Errorf("failed to find scene: %w", err)
	}

	updates := make(map[string]interface{})
	if req.Location != nil {
		updates["location"] = *req.Location
	}
	if req.Time != nil {
		updates["time"] = *req.Time
	}
	if req.Prompt != nil {
		updates["prompt"] = *req.Prompt
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.ImageURL != nil {
		updates["image_url"] = *req.ImageURL
	}
	if req.LocalPath != nil {
		updates["local_path"] = *req.LocalPath
	}

	if len(updates) > 0 {
		if err := s.db.Model(&scene).Updates(updates).Error; err != nil {
			return fmt.Errorf("failed to update scene: %w", err)
		}
	}

	s.log.Infow("Scene info updated", "scene_id", sceneID, "updates", updates)
	return nil
}

func (s *StoryboardCompositionService) DeleteScene(sceneID string) error {
	var scene models.Scene
	if err := s.db.Where("id = ?", sceneID).First(&scene).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("scene not found")
		}
		return fmt.Errorf("failed to find scene: %w", err)
	}

	// 删除场景
	if err := s.db.Delete(&scene).Error; err != nil {
		return fmt.Errorf("failed to delete scene: %w", err)
	}

	s.log.Infow("Scene deleted successfully", "scene_id", sceneID)
	return nil
}

type CreateSceneRequest struct {
	DramaID     uint   `json:"drama_id"`
	EpisodeID   *uint  `json:"episode_id"` // 添加章节ID字段
	Location    string `json:"location"`
	Time        string `json:"time"`
	Prompt      string `json:"prompt"`
	ImageURL    string `json:"image_url"`
	LocalPath   string `json:"local_path"`
	Description string `json:"description"`
}

func (s *StoryboardCompositionService) CreateScene(req *CreateSceneRequest) (*models.Scene, error) {
	scene := &models.Scene{
		DramaID:   req.DramaID,
		EpisodeID: req.EpisodeID, // 设置章节ID
		Location:  req.Location,
		Time:      req.Time,
		Prompt:    req.Prompt,
		Status:    "draft",
	}

	if req.ImageURL != "" {
		scene.ImageURL = &req.ImageURL
		scene.Status = "completed"
	}
	if req.LocalPath != "" {
		scene.LocalPath = &req.LocalPath
	}

	if err := s.db.Create(scene).Error; err != nil {
		return nil, fmt.Errorf("failed to create scene: %w", err)
	}

	s.log.Infow("Scene created successfully", "scene_id", scene.ID, "drama_id", scene.DramaID, "episode_id", req.EpisodeID)
	return scene, nil
}
