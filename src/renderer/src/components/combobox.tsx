import {
  ComboboxButton,
  ComboboxInput,
  ComboboxOption,
  ComboboxOptions,
  Combobox as HeadlessCombobox
} from '@headlessui/react'
import { CaretDownIcon } from '@phosphor-icons/react'
import { cn } from '../utils/cn'

interface ComboboxProps {
  options: string[]
  value: string
  onChange: (value: string) => void
  placeholder?: string
  className?: string
}

export function Combobox({
  options,
  value,
  onChange,
  placeholder,
  className
}: ComboboxProps): React.JSX.Element {
  return (
    <HeadlessCombobox value={value} onChange={(selected) => selected !== null && onChange(selected)}>
      <div className={cn('relative', className)}>
        <ComboboxInput
          className={cn(
            'w-full h-8 px-3 pr-8 text-primary placeholder:text-muted truncate rounded-sm transition',
            'bg-background hover:bg-background-dark/50 border border-b-muted',
            'focus:bg-background-dark/50 focus:border-muted'
          )}
          displayValue={() => value}
          onChange={(e) => onChange(e.target.value)}
          placeholder={placeholder}
        />
        <ComboboxButton className="group absolute inset-y-0 right-0 flex-center px-2.5 cursor-pointer">
          <CaretDownIcon className="size-4 text-secondary shrink-0 transition-all group-data-open:rotate-180" />
        </ComboboxButton>
      </div>

      <ComboboxOptions
        anchor="bottom"
        className="z-50 w-(--input-width) mt-1 p-1 space-y-1 border bg-background/90 backdrop-blur-sm shadow-lg/10 rounded-md transition data-closed:-translate-y-2 data-closed:opacity-0"
        transition
      >
        {options.map((item) => (
          <ComboboxOption
            key={item}
            value={item}
            className={cn(
              'group relative flex items-center min-h-8 py-1 px-3 rounded-sm cursor-pointer transition',
              'hover:bg-background-dark data-selected:bg-background-dark'
            )}
          >
            <span className="break-all cursor-pointer">{item}</span>
            <div className="absolute left-0 w-0.75 h-3.5 rounded-full bg-accent group-data-selected:block hidden" />
          </ComboboxOption>
        ))}
      </ComboboxOptions>
    </HeadlessCombobox>
  )
}
