import { CalendarBlankIcon, TextAaIcon } from '@phosphor-icons/react'
import { useEffect, useState } from 'react'
import { Button } from '../components/button'
import { Combobox } from '../components/combobox'
import {
  SettingsCard,
  SettingsContent,
  SettingsItem,
  SettingsTitle
} from '../components/settings'
import { toast } from '../components/toast'
import { useAnimeStore } from '../store/anime'
import { useConfigStore } from '../store/config'

const RENAME_PRESETS = [
  '{fs_name_cn}/[{typecode}] [{release}] {name_jp}',
  '{fs_name_cn}/[{score}] [{typecode}] [{release}] {name_jp}',
  '{type}/{name_cn} ({name_jp})',
  '[{release}] {name_cn} ({release_week})'
]

const DATE_PRESETS = ['YYMMDD', 'YYYY-MM', 'MMM YYYY']

const FORMAT_VARIABLES = [
  { token: 'name_jp', explain: '日文名' },
  { token: 'name_cn', explain: '中文名' },
  { token: 'fs_name_cn', explain: '首季中文名' },
  { token: 'bangumi_id', explain: 'Bangumi ID' },
  { token: 'type', explain: '动画类型' },
  { token: 'typecode', explain: '类型编号' },
  { token: 'episodes', explain: '章节数量' },
  { token: 'score', explain: '当前评分' },
  { token: 'release', explain: '放送开始日期' },
  { token: 'release_end', explain: '放送结束日期' },
  { token: 'release_week', explain: '放送星期' }
]

export function RenameSetting(): React.JSX.Element | null {
  const config = useConfigStore((s) => s.config)
  const saveFormat = useConfigStore((s) => s.saveFormat)
  const animeList = useAnimeStore((s) => s.animeList)
  const setAnimeList = useAnimeStore((s) => s.setAnimeList)

  const [renameFormat, setRenameFormat] = useState('')
  const [dateFormat, setDateFormat] = useState('')
  const [errorMsg, setErrorMsg] = useState<string | null>(null)

  useEffect(() => {
    if (config) {
      setRenameFormat(config.rename_format)
      setDateFormat(config.date_format)
    }
  }, [config])

  if (!config) return null

  const isDirty = renameFormat !== config.rename_format || dateFormat !== config.date_format

  const handleSave = async (): Promise<void> => {
    const result = await saveFormat(renameFormat, dateFormat, animeList)
    if (!result.ok) {
      const msg = result.error ?? '配置保存失败'
      setErrorMsg(msg)
      toast.error({ title: msg })
      return
    }
    setErrorMsg(null)
    if (result.animeList) {
      setAnimeList(result.animeList)
    }
    toast.success({ title: '配置修改成功' })
  }

  return (
    <SettingsContent>
      <SettingsTitle title="命名规则" />

      <SettingsCard defaultExpanded>
        <SettingsItem
          title="命名格式"
          subtitle="变量必须包含花括号；单斜杠用于文件夹嵌套"
          icon={<TextAaIcon />}
        >
          <div className="flex flex-col items-end gap-1" onClick={(e) => e.stopPropagation()}>
            <Combobox
              options={RENAME_PRESETS}
              value={renameFormat}
              onChange={(val) => {
                setRenameFormat(val)
                if (errorMsg) setErrorMsg(null)
              }}
              className="w-96"
            />
            {errorMsg && <span className="text-xs text-error">{errorMsg}</span>}
          </div>
        </SettingsItem>

        <SettingsItem className="h-auto py-4">
          <div className="flex-1 flex flex-wrap gap-2">
            {FORMAT_VARIABLES.map((v) => (
              <button
                key={v.token}
                type="button"
                onClick={() => setRenameFormat((prev) => `${prev}{${v.token}}`)}
                title={`点击插入 {${v.token}}`}
                className="flex items-center gap-1.5 px-2.5 py-1 text-xs rounded-sm border bg-background hover:bg-background-dark hover:border-accent/60 cursor-pointer transition"
              >
                <code className="font-mono text-accent">{`{${v.token}}`}</code>
                <span className="text-secondary">{v.explain}</span>
              </button>
            ))}
          </div>
        </SettingsItem>
      </SettingsCard>

      <SettingsCard>
        <SettingsItem
          title="日期格式"
          subtitle={
            <span>
              指定 release 的显示格式，
              <button
                type="button"
                className="text-accent hover:underline cursor-pointer"
                onClick={() =>
                  window.api.openExternal(
                    'https://arrow.readthedocs.io/en/latest/guide.html#supported-tokens'
                  )
                }
              >
                查看在线文档
              </button>
            </span>
          }
          icon={<CalendarBlankIcon />}
        >
          <Combobox
            options={DATE_PRESETS}
            value={dateFormat}
            onChange={setDateFormat}
            className="w-52"
          />
        </SettingsItem>
      </SettingsCard>

      <div className="flex justify-end w-full pt-2">
        <Button variant="primary" className="w-28" disabled={!isDirty} onClick={handleSave}>
          保存修改
        </Button>
      </div>
    </SettingsContent>
  )
}
