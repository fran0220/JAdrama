<template>
  <el-card class="grid-group-card" :class="{ 'is-generating': isGenerating }">
    <template #header>
      <div class="card-header">
        <div class="header-left">
          <el-tag :type="statusType" size="small">{{ statusText }}</el-tag>
          <span class="group-number">{{ $t('grid.groupNumber', { number: group.group_number }) || `第 ${group.group_number} 组` }}</span>
          <span class="shot-count">({{ group.shot_count }} 个镜头)</span>
        </div>
        <div class="header-right">
          <el-button
            v-if="group.status === 'pending'"
            type="primary"
            size="small"
            :loading="isGenerating"
            @click="$emit('generate-image', group.id)"
          >
            <el-icon><Picture /></el-icon>
            生成九宫格图
          </el-button>
          <el-button
            v-if="group.status === 'generated'"
            type="success"
            size="small"
            @click="$emit('split-image', group.id)"
          >
            <el-icon><ScissorIcon /></el-icon>
            切割图片
          </el-button>
          <el-button
            v-if="group.status === 'split'"
            type="info"
            size="small"
            disabled
          >
            <el-icon><Check /></el-icon>
            已切割
          </el-button>
        </div>
      </div>
    </template>

    <!-- 场景描述 -->
    <div class="scene-description" v-if="group.scene_description">
      <el-icon><Location /></el-icon>
      <span>{{ group.scene_description }}</span>
    </div>

    <!-- 九宫格图预览 -->
    <div class="grid-image-preview" v-if="gridImageUrl">
      <el-image
        :src="gridImageUrl"
        fit="contain"
        :preview-src-list="[gridImageUrl]"
        class="grid-image"
      />
    </div>

    <!-- 镜头列表 -->
    <div class="shots-grid">
      <div
        v-for="sb in group.storyboards"
        :key="sb.id"
        class="shot-item"
        :class="{ 'has-image': sb.composed_image }"
      >
        <div class="shot-index">{{ (sb.grid_index ?? 0) + 1 }}</div>
        <div class="shot-info">
          <div class="shot-title">{{ sb.title || `镜头 ${sb.storyboard_number}` }}</div>
          <div class="shot-desc" v-if="sb.description">{{ sb.description }}</div>
          <div class="shot-dialogue" v-if="sb.dialogue">
            <el-icon><ChatDotRound /></el-icon>
            {{ sb.dialogue }}
          </div>
          <div class="shot-meta">
            <el-tag size="small" type="info">{{ sb.duration }}s</el-tag>
            <el-tag
              v-for="char in sb.characters"
              :key="char.id"
              size="small"
              type="warning"
            >
              {{ char.name }}
            </el-tag>
          </div>
        </div>
        <div class="shot-image" v-if="sb.composed_image">
          <el-image
            :src="getImageUrl(sb.composed_image)"
            fit="cover"
            class="thumb"
            :preview-src-list="[getImageUrl(sb.composed_image)]"
          />
        </div>
      </div>
    </div>
  </el-card>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Picture, Check, Location, ChatDotRound } from '@element-plus/icons-vue'
import type { GridGroup } from '../../api/grid'

// 用 Scissors 的替代图标
const ScissorIcon = Picture // 没有内置剪刀图标，复用 Picture

const props = defineProps<{
  group: GridGroup
  isGenerating?: boolean
}>()

defineEmits<{
  (e: 'generate-image', groupId: number): void
  (e: 'split-image', groupId: number): void
}>()

const statusType = computed(() => {
  switch (props.group.status) {
    case 'pending': return 'info'
    case 'generated': return 'success'
    case 'split': return 'primary'
    case 'failed': return 'danger'
    default: return 'info'
  }
})

const statusText = computed(() => {
  switch (props.group.status) {
    case 'pending': return '待生成'
    case 'generated': return '已生图'
    case 'split': return '已切割'
    case 'failed': return '失败'
    default: return props.group.status
  }
})

const gridImageUrl = computed(() => {
  if (props.group.grid_image_url) {
    if (props.group.grid_image_url.startsWith('http') || props.group.grid_image_url.startsWith('data:')) {
      return props.group.grid_image_url
    }
    return `/static/${props.group.grid_image_url}`
  }
  if (props.group.grid_local_path) {
    return `/static/${props.group.grid_local_path}`
  }
  return null
})

function getImageUrl(path: string | null): string {
  if (!path) return ''
  if (path.startsWith('http') || path.startsWith('data:')) return path
  return `/static/${path}`
}
</script>

<style scoped>
.grid-group-card {
  margin-bottom: 16px;
  transition: all 0.3s;
}

.grid-group-card.is-generating {
  opacity: 0.7;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 8px;
}

.group-number {
  font-weight: 600;
  font-size: 15px;
}

.shot-count {
  color: var(--el-text-color-secondary);
  font-size: 13px;
}

.scene-description {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  padding: 8px 12px;
  background: var(--el-fill-color-light);
  border-radius: 6px;
  margin-bottom: 12px;
  font-size: 13px;
  color: var(--el-text-color-regular);
  line-height: 1.5;
}

.grid-image-preview {
  margin-bottom: 12px;
  text-align: center;
}

.grid-image {
  max-width: 100%;
  max-height: 400px;
  border-radius: 8px;
  border: 1px solid var(--el-border-color-lighter);
}

.shots-grid {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.shot-item {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 8px;
  border-radius: 6px;
  background: var(--el-fill-color-lighter);
  transition: background 0.2s;
}

.shot-item:hover {
  background: var(--el-fill-color);
}

.shot-item.has-image {
  border-left: 3px solid var(--el-color-success);
}

.shot-index {
  flex-shrink: 0;
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: var(--el-color-primary);
  color: white;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  font-weight: 600;
  margin-top: 2px;
}

.shot-info {
  flex: 1;
  min-width: 0;
}

.shot-title {
  font-weight: 600;
  font-size: 14px;
  margin-bottom: 4px;
}

.shot-desc {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  line-height: 1.4;
  margin-bottom: 4px;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.shot-dialogue {
  font-size: 12px;
  color: var(--el-color-warning);
  display: flex;
  align-items: flex-start;
  gap: 4px;
  margin-bottom: 4px;
}

.shot-meta {
  display: flex;
  gap: 4px;
  flex-wrap: wrap;
}

.shot-image {
  flex-shrink: 0;
}

.shot-image .thumb {
  width: 60px;
  height: 60px;
  border-radius: 4px;
}
</style>
