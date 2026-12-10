import type { ReactNode } from 'react'
import { cn } from '../utils/cn'

export function Page({
  children,
  className
}: {
  children: ReactNode
  className?: string
}): React.JSX.Element {
  return <div className={cn('flex flex-col gap-2 flex-1 min-w-0 min-h-0', className)}>{children}</div>
}

export function PageGroup({
  children,
  className
}: {
  children: ReactNode
  className?: string
}): React.JSX.Element {
  return <div className={cn('flex gap-2 min-h-0 shrink-0', className)}>{children}</div>
}

export function PageBlock({
  children,
  last,
  className
}: {
  children: ReactNode
  last?: boolean
  className?: string
}): React.JSX.Element {
  return (
    <div
      className={cn(
        'flex border rounded-lg bg-background/70 overflow-hidden shrink-0',
        last && 'rounded-b-none border-b-0',
        className
      )}
    >
      {children}
    </div>
  )
}
