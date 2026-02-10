-- 清理 storyboards 表中已废弃的旧流程字段
-- 这些字段已被九宫格流程（GridWorkflow）完全替代
-- GORM AutoMigrate 不会自动删除列，需手动执行此迁移

ALTER TABLE storyboards DROP COLUMN IF EXISTS location;
ALTER TABLE storyboards DROP COLUMN IF EXISTS time;
ALTER TABLE storyboards DROP COLUMN IF EXISTS shot_type;
ALTER TABLE storyboards DROP COLUMN IF EXISTS angle;
ALTER TABLE storyboards DROP COLUMN IF EXISTS movement;
ALTER TABLE storyboards DROP COLUMN IF EXISTS result;
ALTER TABLE storyboards DROP COLUMN IF EXISTS atmosphere;
ALTER TABLE storyboards DROP COLUMN IF EXISTS bgm_prompt;
ALTER TABLE storyboards DROP COLUMN IF EXISTS sound_effect;
