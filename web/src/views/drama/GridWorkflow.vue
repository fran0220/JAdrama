<template>
  <div class="page-container">
    <div class="content-wrapper animate-fade-in">
      <AppHeader :fixed="false" :show-logo="false">
        <template #left>
          <el-button text @click="$router.back()" class="back-btn">
            <el-icon><ArrowLeft /></el-icon>
            <span>返回项目</span>
          </el-button>
          <h1 class="header-title">
            第 {{ episodeNumber }} 集 · 九宫格创作
          </h1>
        </template>
        <template #center>
          <div class="custom-steps">
            <div class="step-item" :class="{ active: currentStep >= 0, current: currentStep === 0 }">
              <div class="step-circle">1</div>
              <span class="step-text">剧本与角色</span>
            </div>
            <el-icon class="step-arrow"><ArrowRight /></el-icon>
            <div class="step-item" :class="{ active: currentStep >= 1, current: currentStep === 1 }">
              <div class="step-circle">2</div>
              <span class="step-text">九宫格分镜</span>
            </div>
            <el-icon class="step-arrow"><ArrowRight /></el-icon>
            <div class="step-item" :class="{ active: currentStep >= 2, current: currentStep === 2 }">
              <div class="step-circle">3</div>
              <span class="step-text">预览与导出</span>
            </div>
          </div>
        </template>
        <template #right>
          <el-button type="primary" @click="handleOneClick" :loading="oneClickLoading" :disabled="!hasScript">
            <el-icon><MagicStick /></el-icon>
            一键生成
          </el-button>
        </template>
      </AppHeader>

      <div class="content-container">
        <!-- Step 1: 剧本与角色 -->
        <div v-show="currentStep === 0" class="step-content">
          <el-card shadow="never" class="stage-card">
            <template #header>
              <div class="card-header-row">
                <h3><el-icon><Document /></el-icon> 剧本内容</h3>
                <el-button v-if="hasScript" type="primary" @click="currentStep = 1">
                  下一步 <el-icon><ArrowRight /></el-icon>
                </el-button>
              </div>
            </template>
            <div v-if="!hasScript" class="generation-form">
              <el-input
                v-model="scriptContent"
                type="textarea"
                placeholder="请粘贴或输入剧本内容..."
                :rows="18"
                class="script-textarea"
              />
              <div class="action-buttons-inline">
                <el-button type="primary" @click="saveScript" :disabled="!scriptContent.trim()">
                  <el-icon><Check /></el-icon>
                  保存剧本
                </el-button>
              </div>
            </div>
            <div v-else class="overview-section">
              <el-input
                v-model="episodeData.script_content"
                type="textarea"
                :rows="12"
                readonly
                class="script-display"
              />
            </div>
          </el-card>

          <!-- 角色区域 -->
          <el-card shadow="never" class="stage-card" v-if="hasScript">
            <template #header>
              <div class="card-header-row">
                <h3><el-icon><User /></el-icon> 角色 ({{ characters.length }})</h3>
                <div class="header-actions">
                  <el-button size="small" @click="extractCharacters" :loading="extractingCharacters">
                    提取角色
                  </el-button>
                  <el-button size="small" type="warning" @click="batchGenerateCharacterImages" :loading="generatingCharImages">
                    批量生成角色图
                  </el-button>
                </div>
              </div>
            </template>
            <div v-if="characters.length > 0" class="character-grid">
              <div v-for="char in characters" :key="char.id" class="character-card">
                <el-image
                  v-if="char.image_url"
                  :src="getImageUrl(char.image_url)"
                  fit="cover"
                  class="char-avatar"
                  :preview-src-list="[getImageUrl(char.image_url)]"
                />
                <el-avatar v-else :size="60" class="char-avatar-placeholder">
                  {{ char.name?.[0] || '?' }}
                </el-avatar>
                <div class="char-info">
                  <div class="char-name">{{ char.name }}</div>
                  <div class="char-role" v-if="char.role">{{ char.role }}</div>
                </div>
              </div>
            </div>
            <el-empty v-else description="暂无角色，点击「提取角色」从剧本中提取" />
          </el-card>
        </div>

        <!-- Step 2: 九宫格分镜 -->
        <div v-show="currentStep === 1" class="step-content">
          <div class="step2-header">
            <el-button @click="currentStep = 0">
              <el-icon><ArrowLeft /></el-icon> 上一步
            </el-button>
            <div class="step2-actions">
              <el-button type="primary" @click="generateGridStoryboards" :loading="generatingStoryboards">
                <el-icon><MagicStick /></el-icon>
                生成九宫格分镜
              </el-button>
              <el-button
                v-if="gridGroups.length > 0"
                type="success"
                @click="batchGenerateImages"
                :loading="batchGeneratingImages"
              >
                <el-icon><Picture /></el-icon>
                批量生成九宫格图
              </el-button>
              <el-button
                v-if="gridGroups.length > 0"
                @click="currentStep = 2"
              >
                下一步 <el-icon><ArrowRight /></el-icon>
              </el-button>
            </div>
          </div>

          <!-- 分组卡片列表 -->
          <div v-if="gridGroups.length > 0" class="grid-groups-list">
            <GridGroupCard
              v-for="group in gridGroups"
              :key="group.id"
              :group="group"
              :is-generating="generatingImageGroupId === group.id"
              @generate-image="handleGenerateImage"
              @split-image="handleSplitImage"
            />
          </div>

          <el-empty v-else-if="!generatingStoryboards" description="暂无分镜，点击「生成九宫格分镜」开始">
            <el-button type="primary" @click="generateGridStoryboards">
              生成九宫格分镜
            </el-button>
          </el-empty>

          <!-- 生成中进度 -->
          <div v-if="generatingStoryboards" class="progress-section">
            <el-progress :percentage="taskProgress" :status="taskStatus" :stroke-width="8" />
            <p class="progress-message">{{ taskMessage }}</p>
          </div>
        </div>

        <!-- Step 3: 预览与导出 -->
        <div v-show="currentStep === 2" class="step-content">
          <div class="step3-header">
            <el-button @click="currentStep = 1">
              <el-icon><ArrowLeft /></el-icon> 上一步
            </el-button>
            <div class="step3-actions">
              <el-button type="primary" @click="batchGenerateVideos" :loading="generatingVideos">
                <el-icon><VideoCamera /></el-icon>
                批量生成视频
              </el-button>
              <el-button type="success" @click="exportVideo" :disabled="!hasAllVideos">
                <el-icon><Download /></el-icon>
                合并导出
              </el-button>
            </div>
          </div>

          <!-- 视频预览列表 -->
          <div v-if="allStoryboards.length > 0" class="video-preview-list">
            <div
              v-for="sb in allStoryboards"
              :key="sb.id"
              class="video-preview-item"
            >
              <div class="preview-thumb">
                <el-image
                  v-if="sb.composed_image"
                  :src="getImageUrl(sb.composed_image)"
                  fit="cover"
                  class="preview-image"
                />
                <div v-else class="preview-placeholder">
                  <el-icon :size="24"><Picture /></el-icon>
                </div>
                <div class="preview-duration">{{ sb.duration }}s</div>
              </div>
              <div class="preview-info">
                <div class="preview-title">{{ sb.storyboard_number }}. {{ sb.title || '未命名' }}</div>
                <div class="preview-desc">{{ sb.description || '' }}</div>
                <div class="preview-status">
                  <el-tag v-if="sb.video_url" type="success" size="small">已生成视频</el-tag>
                  <el-tag v-else-if="sb.composed_image" type="warning" size="small">待生成视频</el-tag>
                  <el-tag v-else type="info" size="small">待处理</el-tag>
                </div>
              </div>
              <div class="preview-video" v-if="sb.video_url">
                <video :src="getImageUrl(sb.video_url)" controls class="mini-video" />
              </div>
            </div>
          </div>

          <el-empty v-else description="暂无分镜数据" />
        </div>
      </div>
    </div>

    <!-- 九宫格预览弹窗 -->
    <GridPreview
      v-model="showPreview"
      :group="previewGroup"
      @generate-image="handleGenerateImage"
      @split-image="handleSplitImage"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ArrowLeft, ArrowRight, Check, Document, User, MagicStick,
  Picture, Setting, VideoCamera, Download
} from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import AppHeader from '../../components/common/AppHeader.vue'
import GridGroupCard from '../../components/editor/GridGroupCard.vue'
import GridPreview from '../../components/editor/GridPreview.vue'
import { gridAPI } from '../../api/grid'
import type { GridGroup, GridStoryboard } from '../../api/grid'
import { dramaAPI } from '../../api/drama'
import request from '../../utils/request'

const route = useRoute()
const router = useRouter()

// 路由参数
const dramaId = computed(() => route.params.id as string)
const episodeNumber = computed(() => route.params.episodeNumber as string)

// 状态
const currentStep = ref(0)
const scriptContent = ref('')
const episodeData = ref<any>({})
const characters = ref<any[]>([])
const gridGroups = ref<GridGroup[]>([])

// 加载状态
const extractingCharacters = ref(false)
const generatingCharImages = ref(false)
const generatingStoryboards = ref(false)
const generatingImageGroupId = ref<number | null>(null)
const batchGeneratingImages = ref(false)
const generatingVideos = ref(false)
const oneClickLoading = ref(false)

// 任务进度
const taskProgress = ref(0)
const taskMessage = ref('')
const taskStatus = ref<'' | 'success' | 'exception'>('')

// 预览
const showPreview = ref(false)
const previewGroup = ref<GridGroup | null>(null)

// 计算属性
const hasScript = computed(() => {
  return episodeData.value?.script_content && episodeData.value.script_content.trim()
})

const allStoryboards = computed(() => {
  const sbs: GridStoryboard[] = []
  for (const group of gridGroups.value) {
    if (group.storyboards) {
      sbs.push(...group.storyboards)
    }
  }
  return sbs.sort((a, b) => a.storyboard_number - b.storyboard_number)
})

const hasAllVideos = computed(() => {
  return allStoryboards.value.length > 0 && allStoryboards.value.every(sb => sb.video_url)
})

// 初始化
onMounted(async () => {
  await loadEpisodeData()
  await loadGridGroups()
})

async function loadEpisodeData() {
  try {
    const drama = await dramaAPI.get(dramaId.value) as any
    const episode = drama?.episodes?.find((ep: any) => ep.episode_number === parseInt(episodeNumber.value))
    if (episode) {
      episodeData.value = episode
      if (episode.characters) {
        characters.value = episode.characters
      }
    }
    // 如果没从 drama 里取到，尝试直接获取
    if (!characters.value.length) {
      const charData = await dramaAPI.getCharacters(dramaId.value) as any
      if (charData?.characters) {
        characters.value = charData.characters
      }
    }
  } catch (err: any) {
    console.error('加载剧集数据失败:', err)
  }
}

async function loadGridGroups() {
  try {
    if (!episodeData.value?.id) return
    const data = await gridAPI.getGridGroups(String(episodeData.value.id))
    gridGroups.value = data?.grid_groups || []
    if (gridGroups.value.length > 0 && currentStep.value === 0 && hasScript.value) {
      currentStep.value = 1
    }
  } catch (err: any) {
    console.error('加载九宫格分组失败:', err)
  }
}

// Step 1 操作
async function saveScript() {
  try {
    const drama = await dramaAPI.get(dramaId.value) as any
    const episode = drama?.episodes?.find((ep: any) => ep.episode_number === parseInt(episodeNumber.value))
    if (episode) {
      await dramaAPI.saveEpisodes(dramaId.value, drama.episodes.map((ep: any) => {
        if (ep.episode_number === parseInt(episodeNumber.value)) {
          return { ...ep, script_content: scriptContent.value }
        }
        return ep
      }))
      episodeData.value = { ...episode, script_content: scriptContent.value }
      ElMessage.success('剧本保存成功')
    }
  } catch (err: any) {
    ElMessage.error('保存失败: ' + (err.message || '未知错误'))
  }
}

async function extractCharacters() {
  if (!episodeData.value?.id) return
  extractingCharacters.value = true
  try {
    const result = await request.post<any>(`/episodes/${episodeData.value.id}/characters/extract`, {})
    if (result?.task_id) {
      ElMessage.info('角色提取任务已创建')
      await pollTask(result.task_id)
      await loadEpisodeData()
      ElMessage.success('角色提取完成')
    }
  } catch (err: any) {
    ElMessage.error('提取角色失败: ' + (err.message || ''))
  } finally {
    extractingCharacters.value = false
  }
}

async function batchGenerateCharacterImages() {
  generatingCharImages.value = true
  try {
    await request.post(`/characters/batch-generate-images`, {
      drama_id: parseInt(dramaId.value),
      character_ids: characters.value.map((c: any) => c.id)
    })
    ElMessage.success('角色图片生成任务已创建')
  } catch (err: any) {
    ElMessage.error('批量生成角色图片失败: ' + (err.message || ''))
  } finally {
    generatingCharImages.value = false
  }
}

// Step 2 操作
async function generateGridStoryboards() {
  if (!episodeData.value?.id) return
  generatingStoryboards.value = true
  taskProgress.value = 0
  taskMessage.value = '正在生成九宫格分镜...'
  taskStatus.value = ''

  try {
    const result = await gridAPI.generateGridStoryboards(String(episodeData.value.id))
    if (result?.task_id) {
      await pollTask(result.task_id, (progress, message) => {
        taskProgress.value = progress
        taskMessage.value = message
      })
      await loadGridGroups()
      ElMessage.success('九宫格分镜生成完成')
      taskStatus.value = 'success'
    }
  } catch (err: any) {
    ElMessage.error('生成失败: ' + (err.message || ''))
    taskStatus.value = 'exception'
  } finally {
    generatingStoryboards.value = false
  }
}

async function handleGenerateImage(groupId: number) {
  generatingImageGroupId.value = groupId
  try {
    const result = await gridAPI.generateGridImage(groupId)
    if (result?.task_id) {
      ElMessage.info('九宫格图片生成中...')
      await pollTask(result.task_id)
      await loadGridGroups()
      ElMessage.success('九宫格图片生成完成')
    }
  } catch (err: any) {
    ElMessage.error('生成图片失败: ' + (err.message || ''))
  } finally {
    generatingImageGroupId.value = null
  }
}

async function handleSplitImage(groupId: number) {
  try {
    await gridAPI.splitGridImage(groupId)
    await loadGridGroups()
    ElMessage.success('图片切割完成')
  } catch (err: any) {
    ElMessage.error('切割失败: ' + (err.message || ''))
  }
}

async function batchGenerateImages() {
  if (!episodeData.value?.id) return
  batchGeneratingImages.value = true
  try {
    const result = await gridAPI.batchGenerateGridImages(String(episodeData.value.id))
    if (result?.task_id) {
      ElMessage.info('批量生成九宫格图片任务已创建')
      await pollTask(result.task_id)
      await loadGridGroups()
      ElMessage.success('批量生成完成')
    }
  } catch (err: any) {
    ElMessage.error('批量生成失败: ' + (err.message || ''))
  } finally {
    batchGeneratingImages.value = false
  }
}

// Step 3 操作
async function batchGenerateVideos() {
  if (!episodeData.value?.id) return
  generatingVideos.value = true
  try {
    const result = await gridAPI.batchGenerateVideos(String(episodeData.value.id))
    if (result?.task_id) {
      ElMessage.info('批量生成视频任务已创建')
      await pollTask(result.task_id)
      await loadGridGroups()
      ElMessage.success('批量生成视频完成')
    }
  } catch (err: any) {
    ElMessage.error('批量生成视频失败: ' + (err.message || ''))
  } finally {
    generatingVideos.value = false
  }
}

async function exportVideo() {
  ElMessage.info('视频合并导出功能开发中...')
}

// 一键生成
async function handleOneClick() {
  if (!episodeData.value?.id) return
  try {
    await ElMessageBox.confirm(
      '一键生成将依次执行：分镜生成 → 九宫格生图 → 切图 → 视频生成，整个过程可能需要较长时间。',
      '确认一键生成',
      { type: 'info' }
    )
  } catch {
    return
  }

  oneClickLoading.value = true
  currentStep.value = 1
  taskProgress.value = 0
  taskMessage.value = '开始一键生成...'
  taskStatus.value = ''

  try {
    const result = await gridAPI.oneClickGenerate(String(episodeData.value.id))
    if (result?.task_id) {
      await pollTask(result.task_id, (progress, message) => {
        taskProgress.value = progress
        taskMessage.value = message
      })
      await loadGridGroups()
      ElMessage.success('一键全流程生成完成！')
      currentStep.value = 2
    }
  } catch (err: any) {
    ElMessage.error('一键生成失败: ' + (err.message || ''))
  } finally {
    oneClickLoading.value = false
  }
}

// 工具函数
function getImageUrl(path: string | null): string {
  if (!path) return ''
  if (path.startsWith('http') || path.startsWith('data:')) return path
  return `/static/${path}`
}

async function pollTask(
  taskId: string,
  onProgress?: (progress: number, message: string) => void,
  interval = 3000,
  maxAttempts = 600
): Promise<any> {
  for (let i = 0; i < maxAttempts; i++) {
    try {
      const task = await request.get<any>(`/tasks/${taskId}`)
      if (onProgress && task) {
        onProgress(task.progress || 0, task.message || '')
      }
      if (task?.status === 'completed') {
        return task.result
      }
      if (task?.status === 'failed') {
        throw new Error(task.error || '任务失败')
      }
    } catch (err: any) {
      if (err.message && err.message !== '任务失败') {
        // 网络错误，继续轮询
      } else {
        throw err
      }
    }
    await new Promise(resolve => setTimeout(resolve, interval))
  }
  throw new Error('任务超时')
}
</script>

<style scoped>
.page-container {
  min-height: 100vh;
  background: var(--el-bg-color-page);
}

.content-wrapper {
  max-width: 1200px;
  margin: 0 auto;
}

.content-container {
  padding: 16px 24px;
}

.custom-steps {
  display: flex;
  align-items: center;
  gap: 8px;
}

.step-item {
  display: flex;
  align-items: center;
  gap: 6px;
  opacity: 0.5;
  transition: all 0.3s;
}

.step-item.active {
  opacity: 1;
}

.step-item.current {
  opacity: 1;
}

.step-item.current .step-circle {
  background: var(--el-color-primary);
  color: white;
  box-shadow: 0 0 0 3px rgba(var(--el-color-primary-rgb), 0.2);
}

.step-circle {
  width: 28px;
  height: 28px;
  border-radius: 50%;
  background: var(--el-fill-color);
  color: var(--el-text-color-secondary);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 13px;
  font-weight: 600;
  transition: all 0.3s;
}

.step-item.active .step-circle {
  background: var(--el-color-primary-light-7);
  color: var(--el-color-primary);
}

.step-text {
  font-size: 13px;
  font-weight: 500;
}

.step-arrow {
  color: var(--el-text-color-placeholder);
  font-size: 14px;
}

.header-title {
  font-size: 16px;
  font-weight: 600;
  margin: 0;
  color: var(--el-text-color-primary);
}

.back-btn {
  margin-right: 8px;
}

.stage-card {
  margin-bottom: 16px;
}

.card-header-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card-header-row h3 {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 0;
  font-size: 15px;
}

.header-actions {
  display: flex;
  gap: 8px;
}

.script-textarea {
  font-size: 14px;
  line-height: 1.6;
}

.script-display :deep(.el-textarea__inner) {
  background: var(--el-fill-color-lighter);
}

.action-buttons-inline {
  margin-top: 12px;
  display: flex;
  justify-content: flex-end;
}

.character-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
  gap: 12px;
}

.character-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 12px;
  border-radius: 8px;
  background: var(--el-fill-color-lighter);
  transition: background 0.2s;
}

.character-card:hover {
  background: var(--el-fill-color);
}

.char-avatar {
  width: 60px;
  height: 60px;
  border-radius: 50%;
  margin-bottom: 8px;
}

.char-avatar-placeholder {
  margin-bottom: 8px;
  background: var(--el-color-primary-light-7);
  color: var(--el-color-primary);
  font-weight: 600;
}

.char-info {
  text-align: center;
}

.char-name {
  font-weight: 600;
  font-size: 13px;
}

.char-role {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

/* Step 2 */
.step2-header,
.step3-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.step2-actions,
.step3-actions {
  display: flex;
  gap: 8px;
}

.grid-groups-list {
  display: flex;
  flex-direction: column;
}

.progress-section {
  max-width: 500px;
  margin: 40px auto;
  text-align: center;
}

.progress-message {
  margin-top: 12px;
  color: var(--el-text-color-secondary);
  font-size: 13px;
}

/* Step 3 */
.video-preview-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.video-preview-item {
  display: flex;
  gap: 12px;
  padding: 10px;
  border-radius: 8px;
  background: var(--el-fill-color-lighter);
  transition: background 0.2s;
}

.video-preview-item:hover {
  background: var(--el-fill-color);
}

.preview-thumb {
  flex-shrink: 0;
  position: relative;
  width: 120px;
  height: 68px;
  border-radius: 6px;
  overflow: hidden;
  background: var(--el-fill-color);
}

.preview-image {
  width: 100%;
  height: 100%;
}

.preview-placeholder {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--el-text-color-placeholder);
}

.preview-duration {
  position: absolute;
  bottom: 2px;
  right: 2px;
  background: rgba(0, 0, 0, 0.7);
  color: white;
  font-size: 11px;
  padding: 1px 4px;
  border-radius: 3px;
}

.preview-info {
  flex: 1;
  min-width: 0;
}

.preview-title {
  font-weight: 600;
  font-size: 14px;
  margin-bottom: 4px;
}

.preview-desc {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  margin-bottom: 4px;
}

.preview-video .mini-video {
  width: 160px;
  height: 90px;
  border-radius: 6px;
}

.animate-fade-in {
  animation: fadeIn 0.3s ease-in-out;
}

@keyframes fadeIn {
  from { opacity: 0; transform: translateY(8px); }
  to { opacity: 1; transform: translateY(0); }
}
</style>
