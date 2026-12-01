import { useQuery } from '@tanstack/react-query'
import { Grid2x2 } from 'lucide-react'
import { Link } from 'react-router'
import { Screen } from '../components/Screen'
import { QUADRANT_ORDER, QUADRANTS, QuadrantIcon } from '../quadrants'
import { matrixQuery } from '../queries'

export const MatrixIcon = ({ size }: { size: number }) => <Grid2x2 size={size} color="var(--color-purple)" strokeWidth={2} className="shrink-0" />

// Whole days since an instant.
export const ageDays = (iso: string, now: Date) => Math.max(0, Math.floor((now.getTime() - Date.parse(iso)) / 86_400_000))

// The Eisenhower matrix as count tiles (Do First, Schedule / Delegate, Delete);
// a tile opens its list. Below: the Unsorted count and the way to Sort.
export default function Matrix() {
  const { data } = useQuery(matrixQuery())
  const now = new Date()
  return (
    <Screen title="Matrix" icon={<MatrixIcon size={28} />}>
      <div className="mt-5 grid grid-cols-2 gap-3">
        {QUADRANT_ORDER.map((q) => {
          const tile = data?.tiles[q]
          return (
            <Link key={q} to={`/matrix/${q}`} data-tile={q} className="flex min-h-28 flex-col gap-1 rounded-2xl bg-bg1 p-3 active:bg-bg3">
              <span className="flex items-center gap-1.5 text-[17px] font-semibold">
                <QuadrantIcon q={q} size={18} />
                {QUADRANTS[q].name}
              </span>
              <span className="text-[28px] leading-9 font-semibold tabular-nums">{tile?.count ?? '–'}</span>
              {tile?.oldest && tile.count > 0 && <span className="text-[15px] text-grey2">oldest {ageDays(tile.oldest, now)} d</span>}
            </Link>
          )
        })}
      </div>
      {!!data?.unsorted && (
        <div className="mt-5 flex items-center justify-between text-[17px]">
          <span data-unsorted>Unsorted {data.unsorted}</span>
          <Link to="/matrix/sort" className="grid h-11 place-items-center rounded-full bg-bg3 px-6 font-semibold active:bg-bg5">
            Sort
          </Link>
        </div>
      )}
    </Screen>
  )
}
