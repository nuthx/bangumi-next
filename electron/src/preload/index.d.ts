import { ElectronAPI } from '@electron-toolkit/preload'
import type { BangumiRenamerAPI } from './index'

declare global {
  interface Window {
    electron: ElectronAPI
    api: BangumiRenamerAPI
  }
}
