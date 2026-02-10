<template>
  <el-dialog
    v-model="visible"
    title="九宫格预览"
    width="80%"
    :close-on-click-modal="false"
    class="grid-preview-dialog"
  >
    <div class="preview-container" v-if="group">
      <!-- 九宫格整图 -->
      <div class="grid-image-section" v-if="gridImageUrl">
        <h4>九宫格整图</h4>
        <el-image
          :src="gridImageUrl"
          fit="contain"
          :preview-src-list="[gridImageUrl]"
          class="full-grid-image"
        />
      </div>

      <!-- 切割后的子图 -->
      <div class="split-images-section" v-if="splitImages.length > 0">
        <h4>切割后的镜头图 ({{ splitImages.length }})</h4>
        <div class="split-grid">
          <div
            v-for="(img, index) in splitImages"
            :key="index"
            class="split-item"
          >
            <el-image
              :src="img.url"
              fit="cover"
              :preview-src-list="splitImages.map(i => i.url)"
              :initial-index="index"
              class="split-image"
            />
            <div class="split-label">
              <span class="split-index">{{ index + 1 }}</span>
              <span class="split-title">{{ img.title || `镜头 ${index + 1}` }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- 无图片时的占位 -->
      <el-empty
        v-if="!gridImageUrl && splitImages.length === 0"
        description="暂无图片，请先生成九宫格图"
      />
    </div>

    <template #footer>
      <el-button @click="visible = false">关闭</el-button>
      <el-button
        v-if="group && group.status === 'pending'"
        type="primary"
        @click="$emit('generate-image', group.id)"
      >
        生成九宫格图
      </el-button>
      <el-button
        v-if="group && group.status === 'generated'"
        type="success"
        @click="$emit('split-image', group.id)"
      >
        切割图片
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { GridGroup } from '../../api/grid'

const props = defineProps<{
  modelValue: boolean
  group: GridGroup | null
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'generate-image', groupId: number): void
  (e: 'split-image', groupId: number): void
}>()

const visible = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

function getImageUrl(path: string | null): string {
  if (!path) return ''
  if (path.startsWith('http') || path.startsWith('data:')) return path
  return `/static/${path}`
}

const gridImageUrl = computed(() => {
  if (!props.group) return null
  if (props.group.grid_image_url) return getImageUrl(props.group.grid_image_url)
  if (props.group.grid_local_path) return getImageUrl(props.group.grid_local_path)
  return null
})

const splitImages = computed(() => {
  if (!props.group?.storyboards) return []
  return props.group.storyboards
    .filter(sb => sb.composed_image)
    .map(sb => ({
      url: getImageUrl(sb.composed_image),
      title: sb.title
    }))
})
</script>

<style scoped>
.preview-container {
  max-height: 70vh;
  overflow-y: auto;
}

.grid-image-section,
.split-images-section {
  margin-bottom: 24px;
}

.grid-image-section h4,
.split-images-section h4 {
  margin-bottom: 12px;
  color: var(--el-text-color-primary);
}

.full-grid-image {
  max-width: 100%;
  border-radius: 8px;
  border: 1px solid var(--el-border-color-lighter);
}

.split-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 12px;
}

.split-item {
  position: relative;
  border-radius: 8px;
  overflow: hidden;
  border: 1px solid var(--el-border-color-lighter);
}

.split-image {
  width: 100%;
  aspect-ratio: 16/9;
}

.split-label {
  padding: 6px 8px;
  background: var(--el-fill-color-light);
  display: flex;
  align-items: center;
  gap: 6px;
}

.split-index {
  width: 20px;
  height: 20px;
  border-radius: 50%;
  background: var(--el-color-primary);
  color: white;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 11px;
  font-weight: 600;
  flex-shrink: 0;
}

.split-title {
  font-size: 12px;
  color: var(--el-text-color-regular);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
