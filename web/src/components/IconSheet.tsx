import { useState } from 'react'
import { colorVar, findIcons, ICON_COLORS, type IconColor } from '../icons'
import { Sheet } from './Sheet'

// The icon picker: a search, the matching icons in the selected colour, the 8
// colour dots and Remove icon. A tap on an icon saves it at once and closes; a
// tap on a dot saves the new colour if an icon is set and stays, to try another.
export function IconSheet({
  kind,
  icon,
  color,
  onPick,
  onClose,
}: {
  kind: 'area' | 'project'
  icon: string | null
  color: string | null
  onPick(icon: string | null, color: IconColor | null): void
  onClose(): void
}) {
  const [query, setQuery] = useState('')
  const [selected, setSelected] = useState<IconColor>(
    ICON_COLORS.includes(color as IconColor) ? (color as IconColor) : kind === 'area' ? 'aqua' : 'blue',
  )
  return (
    <Sheet title="Icon" open onClose={onClose}>
      <div className="flex min-h-0 flex-col px-5 pb-5">
        <input
          type="search"
          aria-label="Search icons"
          placeholder="Search"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          enterKeyHint="search"
          className="h-11 shrink-0 rounded-lg bg-bg3 px-3 text-[17px] text-fg0 outline-none placeholder:text-grey1 focus-visible:ring-2 focus-visible:ring-blue"
        />
        <div className="mt-3 grid min-h-0 grid-cols-6 gap-1 overflow-y-auto">
          {findIcons(query).map(({ name, Icon }) => (
            <button
              key={name}
              type="button"
              aria-label={name}
              aria-pressed={name === icon}
              onClick={() => {
                onPick(name, selected)
                onClose()
              }}
              className="grid h-11 place-items-center rounded-lg active:bg-white/10 aria-pressed:bg-bg3"
            >
              <Icon size={24} color={colorVar(selected)} strokeWidth={1.75} />
            </button>
          ))}
        </div>
        {/* Two rows of four: eight 44 px tap targets do not fit one row on a phone. */}
        <div className="mt-3 grid shrink-0 grid-cols-4 justify-items-center gap-y-1 border-t border-bg3 pt-3">
          {ICON_COLORS.map((c) => (
            <button
              key={c}
              type="button"
              aria-label={c}
              aria-pressed={c === selected}
              onClick={() => {
                setSelected(c)
                if (icon) onPick(icon, c)
              }}
              className="grid size-11 place-items-center rounded-full aria-pressed:ring-2 aria-pressed:ring-fg0"
            >
              <span className="size-7 rounded-full" style={{ background: colorVar(c) }} />
            </button>
          ))}
        </div>
        {icon && (
          <button
            type="button"
            onClick={() => {
              onPick(null, null)
              onClose()
            }}
            className="mt-4 h-11 shrink-0 rounded-full bg-bg3 font-semibold text-red active:bg-bg5"
          >
            Remove icon
          </button>
        )}
      </div>
    </Sheet>
  )
}
