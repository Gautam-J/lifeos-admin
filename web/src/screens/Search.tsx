import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { Search as SearchIcon } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { Screen } from '../components/Screen'
import { useFocusOnMount } from '../keyboard'
import { TodoList } from '../components/TodoRow'
import { searchQuery } from '../queries'
import { KeepProvider, useKeep } from '../useAct'

// Quick Find: the results come 250 ms after the last key; a tap on one opens its card.
export default function Search() {
  const [text, setText] = useState('')
  const [q, setQ] = useState('')
  const field = useRef<HTMLInputElement>(null)
  useFocusOnMount(field)
  useEffect(() => {
    const t = setTimeout(() => setQ(text.trim()), 250)
    return () => clearTimeout(t)
  }, [text])
  const { data } = useQuery({ ...searchQuery(q), enabled: q !== '', placeholderData: keepPreviousData })
  const [rows, keep] = useKeep(q ? data : [])
  return (
    <Screen title="Quick Find" icon={<SearchIcon size={26} color="#8b8f97" className="shrink-0" />}>
      <input
        ref={field}
        type="search"
        autoFocus
        aria-label="Quick Find"
        placeholder="Search to-dos"
        enterKeyHint="search"
        value={text}
        onChange={(e) => setText(e.target.value)}
        className="mt-4 h-[39px] w-full rounded-full bg-[#1f2228] px-4 text-[17px] outline-none placeholder:text-[#8b8f97] focus-visible:ring-2 focus-visible:ring-[#4a80ec]"
      />
      <div className="mt-5">
        <KeepProvider value={keep}>{rows && <TodoList todos={rows} />}</KeepProvider>
        {q && data?.length === 0 && <p className="mt-6 text-center text-[#8b8f97]">No to-dos match.</p>}
      </div>
    </Screen>
  )
}
