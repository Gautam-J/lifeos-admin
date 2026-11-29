import { useEffect, useState } from 'react'

// The spike page: it counts the ping events of the stream. Replaced by the
// real screens later.
export default function App() {
  const [pings, setPings] = useState(0)
  const [last, setLast] = useState('')

  useEffect(() => {
    const source = new EventSource('/api/events')
    source.addEventListener('ping', () => {
      setPings((n) => n + 1)
      setLast(new Date().toTimeString().slice(0, 8))
    })
    return () => source.close()
  }, [])

  return (
    <main className="flex h-full flex-col items-center justify-center gap-2">
      <h1 className="text-2xl font-semibold">LifeOS</h1>
      <p className="text-sm text-neutral-400">
        Live: {pings} pings{last && `, last ${last}`}
      </p>
    </main>
  )
}
