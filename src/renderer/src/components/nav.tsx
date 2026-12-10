import { RocketIcon } from '@phosphor-icons/react'
import { cloneElement, type ReactElement, type ReactNode, useEffect, useState } from 'react'
import { Link, useLocation } from 'react-router-dom'
import type { UpdateInfo } from '@/preload'
import { UpdateDialog } from '../dialogs/update'
import { cn } from '../utils/cn'
import { Button } from './button'

export function Nav({ children }: { children: ReactNode }): React.JSX.Element {
  return <nav className="flex flex-col gap-1 w-46 pb-2 shrink-0">{children}</nav>
}

export function NavSpace(): React.JSX.Element {
  return <div className="w-full flex-1" />
}

export function NavButton({
  path,
  title,
  icon
}: {
  path: string
  title: string
  icon: ReactElement<{ size?: number }>
}): React.JSX.Element {
  const pathname = useLocation().pathname
  const isSelected = pathname === path || (path !== '/' && pathname.startsWith(`${path}/`))

  return (
    <Link
      to={path}
      draggable={false}
      className={cn(
        'group relative flex items-center gap-2 h-9 px-3 rounded-md hover:bg-primary/10 transition',
        isSelected && 'bg-primary/10'
      )}
    >
      {cloneElement(icon, { size: 20 })}
      <span>{title}</span>
      {isSelected && (
        <div className="absolute left-0 w-0.75 h-4 rounded-full bg-accent group-active:h-3 transition-all" />
      )}
    </Link>
  )
}

export function NavUpgrade(): React.JSX.Element | null {
  const [isDialogOpen, setIsDialogOpen] = useState(false)
  const [updateInfo, setUpdateInfo] = useState<UpdateInfo | null>(null)

  useEffect(() => {
    window.api.getLatestRelease().then((info) => {
      if (info) setUpdateInfo(info)
    })
  }, [])

  if (!updateInfo) return null

  return (
    <>
      <Button
        variant="primary"
        className="justify-start h-15 px-3 mb-1 border-none rounded-md"
        onClick={() => setIsDialogOpen(true)}
      >
        <RocketIcon size={20} />
        <div className="flex flex-col items-start gap-0.5">
          <div className="font-medium">发现新版本</div>
          <div className="text-[11px] opacity-90">
            v{updateInfo.version} ({updateInfo.publishDate})
          </div>
        </div>
      </Button>

      <UpdateDialog
        open={isDialogOpen}
        onClose={() => setIsDialogOpen(false)}
        info={updateInfo}
      />
    </>
  )
}
