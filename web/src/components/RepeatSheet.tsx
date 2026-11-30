import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Bell, Check, ChevronLeft, ChevronRight, CircleX, Plus, X } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import { setRepeat } from '../api'
import { MONTHS, shortDate, todayIST, WEEKDAYS } from '../dates'
import { defaultRepeat, everyText, firstOn, onText, ordinal, weekdayOf, withUnit } from '../repeat'
import type { RepeatInput, RepeatRule, Todo } from '../types'
import { refetchWhenIdle } from '../useAct'
import { Sheet } from './Sheet'
import { Column, TimeWheel } from './TimeWheel'
import { showToast } from './Toast'
import { Calendar } from './WhenSheet'

const UNITS = ['day', 'week', 'month', 'year'] as const
const EVERY = Array.from({ length: 30 }, (_, i) => String(i + 1))
const MONTH_DAYS = [...Array.from({ length: 31 }, (_, i) => ordinal(i + 1)), 'last'] // month_day 1–31, then -1
const NTHS = ['1st', '2nd', '3rd', '4th', 'last'] // nth 1–4, then -1
const YEAR_DAYS = Array.from({ length: 31 }, (_, i) => String(i + 1))
const group = 'divide-y divide-[#565c64] overflow-hidden rounded-2xl bg-[#3a3f47]'
const round = 'absolute top-3 grid size-11 place-items-center rounded-full'

// A row of the rule: "Every   week ›".
function Row({ label, value, onClick }: { label: string; value: string; onClick(): void }) {
  return (
    <button type="button" aria-label={`${label} ${value}`} onClick={onClick} className="flex h-12 w-full items-center gap-3 px-4 text-left active:bg-white/10">
      <span className="flex-1">{label}</span>
      <span className="flex min-w-0 items-center gap-0.5 text-[#6d9bf5]">
        <span className="truncate">{value}</span>
        <ChevronRight size={20} className="shrink-0" />
      </span>
    </button>
  )
}

// Two or three wheels over one selection band, as the time wheel.
function Wheels({ children }: { children: ReactNode }) {
  return (
    <div className="relative mt-2 flex justify-center gap-4">
      <div aria-hidden="true" className="absolute inset-x-0 top-[88px] h-11 rounded-full bg-[#505358]" />
      {children}
    </div>
  )
}

// The Repeat sheet (r2/16–20), "Regularly" only: Every, On (per unit),
// Next, Reminder; each opens a panel inside the sheet, ‹ goes back. ✓ makes
// the to-do repeat, or saves a template's rule; onClose(true) then.
export function RepeatSheet({ todo, open, onClose }: { todo: Todo; open: boolean; onClose(saved?: boolean): void }) {
  const qc = useQueryClient()
  const today = todayIST(new Date())
  const [input, setInput] = useState<RepeatInput>(() => defaultRepeat(todo, today))
  const [panel, setPanel] = useState<'rule' | 'every' | 'on' | 'next'>('rule')
  const [wheel, setWheel] = useState(false)
  // Each opening starts from the to-do as it is now.
  const [wasOpen, setWasOpen] = useState(open)
  if (open !== wasOpen) {
    setWasOpen(open)
    if (open) {
      setInput(defaultRepeat(todo, today))
      setPanel('rule')
      setWheel(false)
    }
  }
  const { mutate } = useMutation({
    mutationFn: (i: RepeatInput) => setRepeat(todo.id, i),
    onError: () => showToast("Couldn't save. Try again."),
    onSettled: () => refetchWhenIdle(qc),
  })
  const { rule, next_on: next, remind_time: remind } = input
  // Updates from the latest rule: two wheels may both report in one frame.
  const setRule = (f: (r: RepeatRule) => RepeatRule) => setInput((i) => ({ ...i, rule: f(i.rule) }))
  // An edit of On moves Next to the rule's first day from today; a wheel reporting the day it has changes nothing.
  const setOn = (f: (r: RepeatRule) => RepeatRule) =>
    setInput((i) => {
      const rule = f(i.rule)
      return JSON.stringify(rule) === JSON.stringify(i.rule) ? i : { ...i, rule, next_on: firstOn(rule, today) }
    })
  const day = Number(next.slice(8))

  const toggleWeekday = (d: number) =>
    setOn((r) => {
      const ws = r.weekdays!.includes(d) ? r.weekdays!.filter((x) => x !== d) : [...r.weekdays!, d].sort((a, b) => a - b)
      return ws.length > 0 ? { ...r, weekdays: ws } : r // a week keeps one day at least
    })
  const byDay = rule.month_day != null
  const segment = (on: boolean) => `h-9 flex-1 rounded-full text-[15px] font-semibold ${on ? 'bg-[#5a5f68]' : ''}`

  const buttons =
    panel === 'rule' ? (
      <>
        <button type="button" aria-label="Close" onClick={() => onClose()} className={`${round} left-3 bg-[#464a51] active:bg-[#54585f]`}>
          <X size={24} strokeWidth={2} color="#dcdfe5" />
        </button>
        <button
          type="button"
          aria-label="Save"
          onClick={() => {
            mutate(input)
            onClose(true)
          }}
          className={`${round} right-3 bg-[#4a80ec] active:bg-[#3d6fd6]`}
        >
          <Check size={26} strokeWidth={2.5} />
        </button>
      </>
    ) : (
      <button type="button" aria-label="Back" onClick={() => setPanel('rule')} className={`${round} left-3 bg-[#464a51] active:bg-[#54585f]`}>
        <ChevronLeft size={26} strokeWidth={2} color="#dcdfe5" />
      </button>
    )

  return (
    <Sheet
      title="Repeat"
      open={open}
      onClose={() => onClose()}
      buttons={buttons}
      onEscape={(e) => {
        if (panel === 'rule' && !wheel) return
        e.preventDefault() // Esc goes back to the rule first
        setWheel(false)
        setPanel('rule')
      }}
    >
      {panel === 'rule' && (
        <div className="space-y-4 overflow-y-auto px-5 pb-5">
          <p className="text-[15px] text-[#a1a5ad]">You'll get a new copy regularly, whether you've completed the previous to-do or not.</p>
          <div className={group}>
            <Row label="Every" value={everyText(rule)} onClick={() => setPanel('every')} />
            {rule.unit !== 'day' && <Row label="On" value={onText(rule)} onClick={() => setPanel('on')} />}
          </div>
          <div className={group}>
            <Row label="Next" value={shortDate(next, today)} onClick={() => setPanel('next')} />
          </div>
          {remind ? (
            <div className="flex h-11 items-center gap-3">
              <span className="grid w-7 place-items-center">
                <Bell size={22} fill="#c7cad1" stroke="#c7cad1" />
              </span>
              <span className="flex-1">Reminder</span>
              <button type="button" aria-label={`Reminder ${remind}, change`} onClick={() => setWheel(true)} className="h-11 px-1 text-[#6d9bf5]">
                {remind}
              </button>
              <button type="button" aria-label="Remove reminder" onClick={() => setInput({ ...input, remind_time: null })} className="-mr-2.5 grid size-11 place-items-center">
                <CircleX size={24} fill="#8b8f97" stroke="#2d3137" />
              </button>
            </div>
          ) : (
            <button type="button" onClick={() => setWheel(true)} className="flex h-11 w-full items-center gap-3 text-[#8b8f97] active:bg-white/10">
              <span className="grid w-7 place-items-center">
                <Plus size={24} />
              </span>
              Add Reminder
            </button>
          )}
        </div>
      )}

      {panel === 'every' && (
        <div className="px-5 pb-5">
          <div className="rounded-2xl bg-[#3a3f47] p-4">
            <div className="flex justify-between">
              Every <span className="text-[#6d9bf5]">{everyText(rule)}</span>
            </div>
            <Wheels>
              <Column label="Every" options={EVERY} index={rule.every - 1} onChange={(i) => setRule((r) => ({ ...r, every: i + 1 }))} autoFocus />
              {/* A wheel also reports the index it has: only a new unit resets the days. */}
              <Column
                label="Unit"
                options={[...UNITS]}
                index={UNITS.indexOf(rule.unit)}
                onChange={(i) => setRule((r) => (UNITS[i] === r.unit ? r : withUnit(r, UNITS[i], next)))}
                width="w-24"
              />
            </Wheels>
          </div>
        </div>
      )}

      {panel === 'on' && rule.unit === 'week' && (
        <div className="overflow-y-auto px-5 pb-5">
          {WEEKDAYS.map((w, d) => (
            <button
              key={w}
              type="button"
              aria-pressed={rule.weekdays!.includes(d)}
              onClick={() => toggleWeekday(d)}
              className="flex h-12 w-full items-center justify-between border-b border-[#565c64] text-left active:bg-white/10"
            >
              On {w}
              {rule.weekdays!.includes(d) && <Check size={22} color="#6d9bf5" strokeWidth={2.2} />}
            </button>
          ))}
        </div>
      )}

      {panel === 'on' && rule.unit === 'month' && (
        <div className="px-5 pb-5">
          <div role="group" aria-label="On" className="flex rounded-full bg-[#1f2226] p-1">
            <button type="button" aria-pressed={byDay} onClick={() => setOn((r) => (r.month_day != null ? r : { unit: 'month', every: r.every, month_day: day }))} className={segment(byDay)}>
              Day
            </button>
            <button
              type="button"
              aria-pressed={!byDay}
              onClick={() => setOn((r) => (r.month_day == null ? r : { unit: 'month', every: r.every, nth: Math.min(4, Math.ceil(day / 7)), weekdays: [weekdayOf(next)] }))}
              className={segment(!byDay)}
            >
              Weekday
            </button>
          </div>
          {byDay ? (
            <Wheels>
              <Column
                label="Day"
                options={MONTH_DAYS}
                index={rule.month_day === -1 ? 31 : rule.month_day! - 1}
                onChange={(i) => setOn((r) => ({ ...r, month_day: i === 31 ? -1 : i + 1 }))}
                width="w-24"
                autoFocus
              />
            </Wheels>
          ) : (
            <Wheels>
              <Column
                label="Which"
                options={NTHS}
                index={rule.nth === -1 ? 4 : rule.nth! - 1}
                onChange={(i) => setOn((r) => ({ ...r, nth: i === 4 ? -1 : i + 1 }))}
                autoFocus
              />
              <Column label="Weekday" options={WEEKDAYS} index={rule.weekdays![0]} onChange={(i) => setOn((r) => ({ ...r, weekdays: [i] }))} width="w-40" />
            </Wheels>
          )}
        </div>
      )}

      {panel === 'on' && rule.unit === 'year' && (
        <div className="px-5 pb-5">
          <Wheels>
            <Column label="Month" options={MONTHS} index={rule.month! - 1} onChange={(i) => setOn((r) => ({ ...r, month: i + 1 }))} autoFocus />
            <Column label="Day" options={YEAR_DAYS} index={rule.month_day! - 1} onChange={(i) => setOn((r) => ({ ...r, month_day: i + 1 }))} />
          </Wheels>
        </div>
      )}

      {panel === 'next' && (
        <div className="px-5 pb-5">
          <Calendar
            selected={next}
            onPick={(d) => {
              setInput({ ...input, next_on: d })
              setPanel('rule')
            }}
          />
        </div>
      )}

      {wheel && (
        <div className="absolute right-[-8px] bottom-[58px] w-[268px]">
          <TimeWheel
            value={remind}
            onSet={(t) => {
              setWheel(false)
              setInput({ ...input, remind_time: t })
            }}
            onCancel={() => setWheel(false)}
          />
        </div>
      )}
    </Sheet>
  )
}
