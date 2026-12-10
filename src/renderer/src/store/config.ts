import { create } from 'zustand'
import type { AnimeItem, AppConfig, ThemeMode } from '@/preload'

interface ConfigState {
  config: AppConfig | null
  version: string
  initConfig: () => Promise<AppConfig>
  setTheme: (theme: ThemeMode) => Promise<void>
  saveFormat: (
    renameFormat: string,
    dateFormat: string,
    animeList: AnimeItem[]
  ) => Promise<{ ok: boolean; error?: string; animeList?: AnimeItem[] }>
}

export const useConfigStore = create<ConfigState>((set, get) => ({
  config: null,
  version: '2.1.0',

  initConfig: async () => {
    const [config, version] = await Promise.all([
      window.api.getConfig(),
      window.api.getVersion()
    ])
    document.title = `BangumiRenamer ${version}`
    set({ config, version })
    return config
  },

  setTheme: async (theme) => {
    await window.api.setTheme(theme)
    const current = get().config
    if (current) {
      set({ config: { ...current, theme } })
    }
  },

  saveFormat: async (renameFormat, dateFormat, animeList) => {
    const result = await window.api.saveConfig(renameFormat, dateFormat, animeList)
    if (result.ok) {
      const current = get().config
      if (current) {
        set({
          config: {
            ...current,
            rename_format: renameFormat,
            date_format: dateFormat
          }
        })
      }
    }
    return result
  }
}))
