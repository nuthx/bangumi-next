import { contextBridge, ipcRenderer, webUtils } from 'electron'
import { electronAPI } from '@electron-toolkit/preload'
import type {
  AnalysisProgressEvent,
  AnimeItem,
  AppConfig,
  PingResult,
  RenameResult,
  SaveConfigResult
} from '../shared/types'

const api = {
  getPathForFile: (file: File): string => webUtils.getPathForFile(file),

  getVersion: (): Promise<string> => ipcRenderer.invoke('app:get-version'),
  checkUpdate: (): Promise<boolean> => ipcRenderer.invoke('app:check-update'),
  openExternal: (url: string): Promise<void> => ipcRenderer.invoke('app:open-external', url),
  openFolder: (folderPath: string): Promise<void> =>
    ipcRenderer.invoke('app:open-folder', folderPath),
  pingServices: (): Promise<PingResult> => ipcRenderer.invoke('app:ping'),

  getConfig: (): Promise<AppConfig> => ipcRenderer.invoke('config:get'),
  saveConfig: (
    renameFormat: string,
    dateFormat: string,
    animeList: AnimeItem[]
  ): Promise<SaveConfigResult> =>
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

  renameAll: (animeList: AnimeItem[]): Promise<RenameResult> =>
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
