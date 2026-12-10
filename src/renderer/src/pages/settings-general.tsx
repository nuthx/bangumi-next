import { FolderOpenIcon, ImageIcon, SunIcon } from '@phosphor-icons/react'
import type { ThemeMode } from '@/preload'
import { Button } from '../components/button'
import { Select } from '../components/select'
import {
  SettingsCard,
  SettingsContent,
  SettingsItem,
  SettingsTitle
} from '../components/settings'
import { useConfigStore } from '../store/config'

const THEME_OPTIONS: Array<{ value: ThemeMode; label: string }> = [
  { value: 'system', label: '跟随系统' },
  { value: 'light', label: '浅色' },
  { value: 'dark', label: '深色' }
]

export function GeneralSetting(): React.JSX.Element | null {
  const config = useConfigStore((s) => s.config)
  const setTheme = useConfigStore((s) => s.setTheme)

  if (!config) return null

  return (
    <SettingsContent>
      <SettingsTitle title="个性化" />

      <SettingsCard>
        <SettingsItem title="主题模式" subtitle="选择界面的显示风格" icon={<SunIcon />}>
          <Select
            options={THEME_OPTIONS}
            value={config.theme}
            onChange={setTheme}
            className="w-44"
          />
        </SettingsItem>
      </SettingsCard>

      <SettingsTitle title="存储目录" />

      <SettingsCard>
        <SettingsItem title="动画海报" subtitle={config.poster_folder} icon={<ImageIcon />}>
          <Button onClick={() => window.api.openFolder(config.poster_folder)}>打开</Button>
        </SettingsItem>
      </SettingsCard>

      <SettingsCard>
        <SettingsItem title="日志" subtitle={config.log_folder} icon={<FolderOpenIcon />}>
          <Button onClick={() => window.api.openFolder(config.log_folder)}>打开</Button>
        </SettingsItem>
      </SettingsCard>
    </SettingsContent>
  )
}
