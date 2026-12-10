import * as RadixContextMenu from '@radix-ui/react-context-menu'
import type { ReactNode } from 'react'
import { cn } from '../utils/cn'

export const ContextMenuRoot = RadixContextMenu.Root
export const ContextMenuTrigger = RadixContextMenu.Trigger

export function ContextMenuContent({
  children,
  className
}: {
  children: ReactNode
  className?: string
}): React.JSX.Element {
  return (
    <RadixContextMenu.Portal>
      <RadixContextMenu.Content
        className={cn(
          'z-50 min-w-44 p-1 bg-background/90 backdrop-blur-sm border shadow-lg/15 rounded-lg',
          className
        )}
      >
        {children}
      </RadixContextMenu.Content>
    </RadixContextMenu.Portal>
  )
}

export function ContextMenuItem({
  title,
  icon,
  onSelect,
  danger
}: {
  title: string
  icon?: ReactNode
  onSelect: () => void
  danger?: boolean
}): React.JSX.Element {
  return (
    <RadixContextMenu.Item
      onSelect={onSelect}
      className={cn(
        'flex items-center gap-2.5 w-full px-3 h-8 rounded-sm cursor-pointer outline-none transition',
        'data-highlighted:bg-background-dark',
        danger && 'data-highlighted:text-error'
      )}
    >
      {icon}
      <span>{title}</span>
    </RadixContextMenu.Item>
  )
}

export function ContextMenuSeparator(): React.JSX.Element {
  return <RadixContextMenu.Separator className="mx-1 my-1.5 h-px bg-border" />
}
