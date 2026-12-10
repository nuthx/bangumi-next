import type { ReactNode } from 'react'
import { cn } from '../utils/cn'

export function AppWindow({ children }: { children: ReactNode }): React.JSX.Element {
  const isMac = window.api.platform === 'darwin'
  return (
    <div
      className={cn(
        'flex flex-col h-screen',
        isMac ? 'bg-background-dark/80' : 'bg-background-dark'
      )}
    >
      {children}
    </div>
  )
}

export function TitleBar(): React.JSX.Element {
  const isMac = window.api.platform === 'darwin'
  return <div className={cn('w-full shrink-0 app-drag', isMac ? 'h-9' : 'h-2')} />
}

export function MainContent({ children }: { children: ReactNode }): React.JSX.Element {
  return <div className="flex-1 flex gap-2 px-2 overflow-hidden">{children}</div>
}
