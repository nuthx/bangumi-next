import { contextBridge, ipcRenderer, webUtils } from 'electron'
import { electronAPI } from '@electron-toolkit/preload'

export interface RelateAnime {
  id: string
  nameCN: string
  date: string
  type: number
  platform: string
}

export interface AnimeItem {
  id: number
  file_name: string
  file_path: string
  final_name: string
  final_dir: string
  final_path: string
  bangumi_id: string
  name_jp: string
  name_jp_anilist: string
  name_romaji: string
  name_cn: string
  poster: string
  poster_url: string
  type: string
  typecode: string
  release: string
  release_raw: string
  release_end: string
  release_end_raw: string
  release_week: string
  episodes: string
  score: string
  fs_id: string
  fs_name_cn: string
  relate: RelateAnime[]
  status?: string
  failed?: boolean
}

export type ThemeMode = 'system' | 'light' | 'dark'

export interface AppConfig {
  version: string
  theme: ThemeMode
  rename_format: string
  date_format: string
  poster_folder: string
  log_folder: string
}

export interface UpdateInfo {
  version: string
  publishDate: string
  releaseNotes: string
}

export interface AnalysisProgressEvent {
  type: 'anime_state' | 'progress' | 'anime_done'
  animeId: number
  state?: string
  addedCount?: number
  anime?: AnimeItem
}

const api = {
  platform: process.platform,
  getPathForFile: (file: File): string => webUtils.getPathForFile(file),

  getVersion: (): Promise<string> => ipcRenderer.invoke('app:get-version'),
  checkUpdate: (): Promise<boolean> => ipcRenderer.invoke('app:check-update'),
  getLatestRelease: (): Promise<UpdateInfo | null> =>
    ipcRenderer.invoke('app:get-latest-release'),
  setTheme: (theme: ThemeMode): Promise<void> => ipcRenderer.invoke('app:set-theme', theme),
  openExternal: (url: string): Promise<void> => ipcRenderer.invoke('app:open-external', url),
  openFolder: (folderPath: string): Promise<void> =>
    ipcRenderer.invoke('app:open-folder', folderPath),
  pingServices: (): Promise<{ anilist: boolean; bangumi: boolean }> =>
    ipcRenderer.invoke('app:ping'),

  getConfig: (): Promise<AppConfig> => ipcRenderer.invoke('config:get'),
  saveConfig: (
    renameFormat: string,
    dateFormat: string,
    animeList: AnimeItem[]
  ): Promise<{ ok: boolean; error?: string; animeList?: AnimeItem[] }> =>
    ipcRenderer.invoke('config:save', renameFormat, dateFormat, animeList),

  addFolders: (
    animeId: number,
    animeList: AnimeItem[],
    filePaths: string[]
  ): Promise<{ animeId: number; animeList: AnimeItem[] }> =>
    ipcRenderer.invoke('anime:add-folders', animeId, animeList, filePaths),

  analyzeAll: (animeList: AnimeItem[]): Promise<AnimeItem[]> =>
    ipcRenderer.invoke('anime:analyze-all', animeList),

  analyzeById: (anime: AnimeItem, bangumiId: string): Promise<AnimeItem> =>
    ipcRenderer.invoke('anime:analyze-by-id', anime, bangumiId),

  renameAll: (animeList: AnimeItem[]): Promise<{ ok: boolean; error?: string }> =>
    ipcRenderer.invoke('anime:rename', animeList),

  onAnalysisProgress: (callback: (event: AnalysisProgressEvent) => void): (() => void) => {
    const listener = (
      _ipcEvent: Electron.IpcRendererEvent,
      payload: AnalysisProgressEvent
    ): void => {
      callback(payload)
    }
    ipcRenderer.on('anime:analysis-progress', listener)
    return () => {
      ipcRenderer.removeListener('anime:analysis-progress', listener)
    }
  }
}

export type BangumiRenamerAPI = typeof api

if (process.contextIsolated) {
  try {
    contextBridge.exposeInMainWorld('electron', electronAPI)
    contextBridge.exposeInMainWorld('api', api)
  } catch (error) {
    console.error(error)
  }
} else {
  // @ts-ignore (define in dts)
  window.electron = electronAPI
  // @ts-ignore (define in dts)
  window.api = api
}
