-- 九宫格分镜改革迁移
-- 新建 grid_groups 表
CREATE TABLE IF NOT EXISTS grid_groups (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    episode_id BIGINT UNSIGNED NOT NULL,
    group_number INT NOT NULL,
    scene_description TEXT,
    aspect_ratio VARCHAR(10) DEFAULT '16:9',
    grid_image_url TEXT,
    grid_local_path TEXT,
    status VARCHAR(20) DEFAULT 'pending',
    shot_count INT DEFAULT 9,
    created_at DATETIME(3),
    updated_at DATETIME(3),
    deleted_at DATETIME(3),
    INDEX idx_grid_groups_episode_id (episode_id),
    INDEX idx_grid_groups_deleted_at (deleted_at)
);

-- storyboards 表新增字段
ALTER TABLE storyboards ADD COLUMN grid_group_id BIGINT UNSIGNED AFTER episode_id;
ALTER TABLE storyboards ADD COLUMN grid_index INT AFTER grid_group_id;
ALTER TABLE storyboards ADD INDEX idx_storyboards_grid_group_id (grid_group_id);
