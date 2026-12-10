import { create } from 'zustand'
import type { AnalysisProgressEvent, AnimeItem } from '@/preload'
import { toast } from '../components/toast'

interface AnimeState {
  animeList: AnimeItem[]
  nextId: number
  selectedRow: number | null
  isAnalyzing: boolean
  progressValue: number
  progressMax: number
  stateText: string

  setAnimeList: (list: AnimeItem[]) => void
  selectRow: (row: number | null) => void
  addFolders: (filePaths: string[]) => Promise<void>
  clearList: () => void
  removeAnime: (row: number) => void
  startAnalysis: () => Promise<void>
  analyzeById: (row: number, bangumiId: string) => Promise<void>
  startRename: () => Promise<void>
  applyProgressEvent: (event: AnalysisProgressEvent) => void
}

export const useAnimeStore = create<AnimeState>((set, get) => ({
  animeList: [],
  nextId: 0,
  selectedRow: null,
  isAnalyzing: false,
  progressValue: 0,
  progressMax: 1,
  stateText: '',

  setAnimeList: (animeList) => set({ animeList }),

  selectRow: (selectedRow) => set({ selectedRow }),

  addFolders: async (filePaths) => {
    if (filePaths.length === 0) return
    const { nextId, animeList } = get()
    const result = await window.api.addFolders(nextId, animeList, filePaths)
    const addedCount = result.animeList.length - animeList.length
    set({ nextId: result.animeId, animeList: result.animeList })
    if (addedCount > 0) {
      toast.success({ title: `已添加 ${addedCount} 个动画文件夹` })
    }
  },

  clearList: () => {
    if (get().animeList.length === 0) {
      toast.warning({ title: '列表为空' })
      return
    }
    set({
      animeList: [],
      nextId: 0,
      selectedRow: null,
      progressValue: 0,
      progressMax: 1,
      stateText: ''
    })
    toast.success({ title: '列表已清空' })
  },

  removeAnime: (row) => {
    set((state) => {
      const nextList = state.animeList
        .filter((_, idx) => idx !== row)
        .map((item, idx) => ({ ...item, id: idx }))
      let nextSelected = state.selectedRow
      if (nextSelected !== null) {
        if (nextSelected === row) nextSelected = null
        else if (nextSelected > row) nextSelected -= 1
      }
      return {
        animeList: nextList,
        nextId: nextList.length,
        selectedRow: nextSelected
      }
    })
  },

  startAnalysis: async () => {
    const { animeList } = get()
    if (animeList.length === 0) {
      toast.warning({ title: '请先添加文件夹' })
      return
    }

    set({
      isAnalyzing: true,
      selectedRow: null,
      progressValue: 0,
      progressMax: animeList.length * 6,
      stateText: '正在分析中，请稍后'
    })

    const startTime = Date.now()
    const results = await window.api.analyzeAll(animeList)
    const elapsed = ((Date.now() - startTime) / 1000).toFixed(1)

    set({
      animeList: results,
      isAnalyzing: false,
      selectedRow: results.length > 0 ? 0 : null,
      stateText: `分析完成，共 ${results.length} 个动画，耗时 ${elapsed} 秒`
    })
  },

  analyzeById: async (row, bangumiId) => {
    const target = get().animeList[row]
    if (!target) return

    set({ stateText: '正在重新分析，请稍后' })
    const updated = await window.api.analyzeById(target, bangumiId)

    set((state) => ({
      animeList: state.animeList.map((item, idx) => (idx === row ? updated : item)),
      selectedRow: updated.final_name ? row : state.selectedRow,
      stateText: updated.final_name
        ? `搜索完成：${updated.name_cn}`
        : '搜索失败，请检查 Bangumi ID'
    }))

    if (!updated.final_name) {
      toast.warning({ title: '未找到对应的动画信息' })
    }
  },

  startRename: async () => {
    const { animeList } = get()
    const result = await window.api.renameAll(animeList)
    if (!result.ok) {
      toast.warning({ title: result.error ?? '重命名失败' })
      return
    }
    set({
      animeList: [],
      nextId: 0,
      selectedRow: null,
      progressValue: 0,
      progressMax: 1,
      stateText: ''
    })
    toast.success({ title: '重命名完成' })
  },

  applyProgressEvent: (event) => {
    if (event.type === 'anime_state' && event.state !== undefined) {
      set((state) => ({
        animeList: state.animeList.map((item) =>
          item.id === event.animeId ? { ...item, status: event.state } : item
        )
      }))
    } else if (event.type === 'progress' && event.addedCount !== undefined) {
      set((state) => ({ progressValue: state.progressValue + event.addedCount! }))
    } else if (event.type === 'anime_done' && event.anime) {
      set((state) => ({
        animeList: state.animeList.map((item) =>
          item.id === event.animeId ? event.anime! : item
        )
      }))
    }
  }
}))
