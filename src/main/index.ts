import { app, shell, BrowserWindow, ipcMain, nativeTheme, protocol, net } from 'electron'
import { join } from 'path'
import { pathToFileURL } from 'url'
import { electronApp, optimizer, is } from '@electron-toolkit/utils'
import icon from '../../resources/icon.png?asset'
import type { AnalysisProgressEvent, AnimeItem, AppConfig, ThemeMode } from '@/preload'
import {
  DEFAULT_THEME,
  checkConfigVersion,
  checkNameFormat,
  getLogFolder,
  getPosterFolder,
  readConfig,
  writeConfig
} from './module/config'
import { createAnimeData } from './module/data'
import { analyzeAnime, getFinal, pingEndpoint } from './module/analysis'
import { checkRename, startRename } from './module/rename'
import { CURRENT_VERSION, checkHasUpdate, fetchLatestRelease } from './module/version'

protocol.registerSchemesAsPrivileged([
  {
    scheme: 'poster',
    privileges: {
      standard: true,
      secure: true,
      supportFetchAPI: true
    }
  }
])

function createWindow(): BrowserWindow {
  const isMac = process.platform === 'darwin'
  const mainWindow = new BrowserWindow({
    width: 1280,
    height: 760,
    minWidth: 1080,
    minHeight: 640,
    show: false,
    title: `BangumiRenamer ${CURRENT_VERSION}`,
    autoHideMenuBar: true,
    ...(isMac
      ? {
          titleBarStyle: 'hiddenInset',
          trafficLightPosition: { x: 14, y: 12 },
          vibrancy: 'under-window',
          visualEffectState: 'active',
          backgroundColor: '#00000000'
        }
      : {
          backgroundColor: '#f5f5f5'
        }),
    ...(process.platform === 'linux' ? { icon } : {}),
    webPreferences: {
      preload: join(__dirname, '../preload/index.mjs'),
      sandbox: false
    }
  })

  mainWindow.on('ready-to-show', () => {
    mainWindow.show()
  })

  mainWindow.webContents.setWindowOpenHandler((details) => {
    shell.openExternal(details.url)
    return { action: 'deny' }
  })

  if (is.dev && process.env['ELECTRON_RENDERER_URL']) {
    mainWindow.loadURL(process.env['ELECTRON_RENDERER_URL'])
  } else {
    mainWindow.loadFile(join(__dirname, '../renderer/index.html'))
  }

  return mainWindow
}

function registerIpcHandlers(): void {
  ipcMain.handle('app:get-version', () => CURRENT_VERSION)

  ipcMain.handle('app:check-update', async () => {
    return checkHasUpdate()
  })

  ipcMain.handle('app:get-latest-release', async () => {
    return fetchLatestRelease()
  })

  ipcMain.handle('app:set-theme', (_event, theme: ThemeMode) => {
    nativeTheme.themeSource = theme
    writeConfig('Application', 'theme', theme)
  })

  ipcMain.handle('app:open-external', async (_event, url: string) => {
    await shell.openExternal(url)
  })

  ipcMain.handle('app:open-folder', async (_event, folderPath: string) => {
    await shell.openPath(folderPath)
  })

  ipcMain.handle('app:ping', async () => {
    const [anilist, bangumi] = await Promise.all([
      pingEndpoint('https://anilist.co/'),
      pingEndpoint('https://api.bgm.tv/')
    ])
    return { anilist, bangumi }
  })

  ipcMain.handle('config:get', (): AppConfig => {
    const rawTheme = readConfig('Application', 'theme')
    const theme: ThemeMode =
      rawTheme === 'light' || rawTheme === 'dark' || rawTheme === 'system'
        ? rawTheme
        : DEFAULT_THEME
    return {
      version: readConfig('Application', 'version'),
      theme,
      rename_format: readConfig('Format', 'rename_format'),
      date_format: readConfig('Format', 'date_format'),
      poster_folder: getPosterFolder(),
      log_folder: getLogFolder()
    }
  })

  ipcMain.handle(
    'config:save',
    (_event, renameFormat: string, dateFormat: string, animeList: AnimeItem[]) => {
      const error = checkNameFormat(renameFormat)
      if (error) {
        return { ok: false, error }
      }
      writeConfig('Format', 'rename_format', renameFormat)
      writeConfig('Format', 'date_format', dateFormat)

      const updatedList = animeList.map((anime) => getFinal({ ...anime }))
      return { ok: true, animeList: updatedList }
    }
  )

  ipcMain.handle(
    'anime:add-folders',
    (_event, animeId: number, animeList: AnimeItem[], filePaths: string[]) => {
      return createAnimeData(animeId, animeList, filePaths)
    }
  )

  ipcMain.handle(
    'anime:analyze-all',
    async (event, animeList: AnimeItem[]): Promise<AnimeItem[]> => {
      const sendProgress = (payload: AnalysisProgressEvent): void => {
        if (!event.sender.isDestroyed()) {
          event.sender.send('anime:analysis-progress', payload)
        }
      }

      const results = await Promise.all(
        animeList.map((anime) =>
          analyzeAnime(anime, {
            onProgress: sendProgress
          })
        )
      )

      return results
    }
  )

  ipcMain.handle(
    'anime:analyze-by-id',
    async (event, anime: AnimeItem, bangumiId: string): Promise<AnimeItem> => {
      const sendProgress = (payload: AnalysisProgressEvent): void => {
        if (!event.sender.isDestroyed()) {
          event.sender.send('anime:analysis-progress', payload)
        }
      }

      return analyzeAnime(anime, {
        manualId: bangumiId,
        onProgress: sendProgress
      })
    }
  )

  ipcMain.handle('anime:rename', (_event, animeList: AnimeItem[]) => {
    const error = checkRename(animeList)
    if (error) {
      return { ok: false, error }
    }
    try {
      startRename(animeList)
      return { ok: true }
    } catch (err) {
      return { ok: false, error: err instanceof Error ? err.message : String(err) }
    }
  })
}

app.whenReady().then(() => {
  electronApp.setAppUserModelId('com.nuthx.bangumirenamer')

  checkConfigVersion()

  const savedTheme = readConfig('Application', 'theme')
  if (savedTheme === 'light' || savedTheme === 'dark' || savedTheme === 'system') {
    nativeTheme.themeSource = savedTheme
  }

  protocol.handle('poster', (request) => {
    const fileName = decodeURIComponent(new URL(request.url).pathname.replace(/^\/+/, ''))
    const posterPath = join(getPosterFolder(), fileName)
    return net.fetch(pathToFileURL(posterPath).toString())
  })

  app.on('browser-window-created', (_, window) => {
    optimizer.watchWindowShortcuts(window)
  })

  registerIpcHandlers()
  createWindow()

  app.on('activate', function () {
    if (BrowserWindow.getAllWindows().length === 0) createWindow()
  })
})

app.on('window-all-closed', () => {
  if (process.platform !== 'darwin') {
    app.quit()
  }
})
