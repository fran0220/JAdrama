package models

import (
	"time"

	"gorm.io/gorm"
)

// GridGroup 九宫格分镜组，一个 GridGroup 对应一张九宫格图片，包含多个 Storyboard
type GridGroup struct {
	ID               uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	EpisodeID        uint           `gorm:"not null;index" json:"episode_id"`
	GroupNumber      int            `gorm:"not null" json:"group_number"`
	SceneDescription *string        `gorm:"type:text" json:"scene_description"`
	AspectRatio      string         `gorm:"type:varchar(10);default:'16:9'" json:"aspect_ratio"`
	GridImageURL     *string        `gorm:"type:text" json:"grid_image_url"`
	GridLocalPath    *string        `gorm:"type:text" json:"grid_local_path"`
	Status           string         `gorm:"type:varchar(20);default:'pending'" json:"status"`
	ShotCount        int            `gorm:"default:9" json:"shot_count"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`

	Episode     Episode      `gorm:"foreignKey:EpisodeID" json:"episode,omitempty"`
	Storyboards []Storyboard `gorm:"foreignKey:GridGroupID" json:"storyboards,omitempty"`
}

func (g *GridGroup) TableName() string {
	return "grid_groups"
}
