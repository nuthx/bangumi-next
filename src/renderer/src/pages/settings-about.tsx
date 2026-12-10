import {
  ArrowClockwiseIcon,
  ChatsIcon,
  FileTextIcon,
  GithubLogoIcon,
  GlobeIcon
} from '@phosphor-icons/react'
import { useCallback, useEffect, useState } from 'react'
import logoIcon from '../assets/logo-icon.svg'
import logoText from '../assets/logo-text.svg'
import { Badge } from '../components/badge'
import { Button } from '../components/button'
import {
  SettingsCard,
  SettingsContent,
  SettingsItem,
  SettingsTitle
} from '../components/settings'
import { useConfigStore } from '../store/config'

type PingStatus = 'testing' | 'online' | 'offline'

function StatusBadge({ status }: { status: PingStatus }): React.JSX.Element {
  if (status === 'testing') return <Badge variant="outline">Testing...</Badge>
  if (status === 'online') return <Badge variant="success">Online</Badge>
  return <Badge variant="danger">Offline</Badge>
}

export function AboutSetting(): React.JSX.Element {
  const version = useConfigStore((s) => s.version)
  const [anilistStatus, setAnilistStatus] = useState<PingStatus>('testing')
  const [bangumiStatus, setBangumiStatus] = useState<PingStatus>('testing')

  const runPing = useCallback(() => {
    setAnilistStatus('testing')
    setBangumiStatus('testing')
    window.api.pingServices().then((res) => {
      setAnilistStatus(res.anilist ? 'online' : 'offline')
      setBangumiStatus(res.bangumi ? 'online' : 'offline')
    })
  }, [])

  useEffect(() => {
    runPing()
  }, [runPing])

  return (
    <SettingsContent>
      <div className="flex-center flex-col gap-3 py-8">
        <img
          src={logoIcon}
          alt="BangumiRenamer"
          className="size-22 rounded-2xl shadow-md"
          draggable={false}
        />
        <img
          src={logoText}
          alt="BangumiRenamer"
          className="w-54 pt-3 dark:invert"
          draggable={false}
        />
        <p className="text-secondary">
          略微先进的动画文件夹重命名工具 · Version {version}
        </p>
      </div>

      <SettingsTitle title="服务状态" />

      <SettingsCard>
        <SettingsItem
          title="API 连通性检测"
          subtitle="检测 AniList 与 Bangumi 接口是否可正常访问"
          icon={<GlobeIcon />}
        >
          <div className="flex items-center gap-2">
            <span className="text-xs text-secondary">AniList</span>
            <StatusBadge status={anilistStatus} />
            <span className="text-xs text-secondary ml-1">Bangumi</span>
            <StatusBadge status={bangumiStatus} />
            <Button className="px-2.5 ml-1" title="重新检测" onClick={runPing}>
              <ArrowClockwiseIcon className="size-4" />
            </Button>
          </div>
        </SettingsItem>
      </SettingsCard>

      <SettingsTitle title="项目链接" />

      <SettingsCard>
        <SettingsItem
          title="GitHub"
          subtitle="看看作者今天 Work 了没，顺手来个 Star 吧"
          icon={<GithubLogoIcon />}
        >
          <Button
            onClick={() => window.api.openExternal('https://github.com/nuthx/bangumi-renamer')}
          >
            打开
          </Button>
        </SettingsItem>
      </SettingsCard>

      <SettingsCard>
        <SettingsItem
          title="反馈"
          subtitle="欢迎反馈软件问题，或提出功能建议"
          icon={<ChatsIcon />}
        >
          <Button
            onClick={() =>
              window.api.openExternal('https://github.com/nuthx/bangumi-renamer/issues')
            }
          >
            反馈
          </Button>
        </SettingsItem>
      </SettingsCard>

      <SettingsCard>
        <SettingsItem
          title="更新记录"
          subtitle="查看 Bangumi Renamer 的更新日志"
          icon={<FileTextIcon />}
        >
          <Button
            onClick={() =>
              window.api.openExternal('https://github.com/nuthx/bangumi-renamer/releases')
            }
          >
            查看
          </Button>
        </SettingsItem>
      </SettingsCard>
    </SettingsContent>
  )
}
