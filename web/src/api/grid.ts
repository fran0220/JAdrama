import request from '../utils/request'

// 九宫格分镜相关 API
export interface GridGroup {
  id: number
  episode_id: number
  group_number: number
  scene_description: string | null
  aspect_ratio: string
  grid_image_url: string | null
  grid_local_path: string | null
  status: string // pending | generated | split | failed
  shot_count: number
  storyboards: GridStoryboard[]
  created_at: string
  updated_at: string
}

export interface GridStoryboard {
  id: number
  episode_id: number
  grid_group_id: number | null
  grid_index: number | null
  storyboard_number: number
  title: string | null
  description: string | null
  action: string | null
  dialogue: string | null
  duration: number
  composed_image: string | null
  video_url: string | null
  status: string
  characters: Array<{
    id: number
    name: string
    image_url: string | null
  }>
}

export interface TaskResponse {
  task_id: string
  status: string
  message: string
}

export const gridAPI = {
  // 生成九宫格分镜
  generateGridStoryboards(episodeId: string, model?: string) {
    return request.post<TaskResponse>(`/episodes/${episodeId}/grid-storyboards`, { model })
  },

  // 获取九宫格分组列表
  getGridGroups(episodeId: string) {
    return request.get<{ grid_groups: GridGroup[]; total: number }>(
      `/episodes/${episodeId}/grid-groups`
    )
  },

  // 为某组生成九宫格图片
  generateGridImage(groupId: number) {
    return request.post<TaskResponse>(`/grid-groups/${groupId}/generate-image`)
  },

  // 切割九宫格图片
  splitGridImage(groupId: number) {
    return request.post<{ paths: string[]; count: number }>(`/grid-groups/${groupId}/split`)
  },

  // 批量生成所有组的九宫格图片
  batchGenerateGridImages(episodeId: string) {
    return request.post<TaskResponse>(`/episodes/${episodeId}/grid-images/batch`)
  },

  // 批量生成所有视频
  batchGenerateVideos(episodeId: string) {
    return request.post<TaskResponse>(`/episodes/${episodeId}/grid-videos/batch`)
  },

  // 一键全流程
  oneClickGenerate(episodeId: string, model?: string) {
    return request.post<TaskResponse>(`/episodes/${episodeId}/one-click`, { model })
  }
}
