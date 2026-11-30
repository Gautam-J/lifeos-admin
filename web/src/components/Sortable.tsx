import { DndContext, KeyboardSensor, MouseSensor, TouchSensor, useSensor, useSensors, type DragEndEvent } from '@dnd-kit/core'
import { arrayMove, SortableContext, sortableKeyboardCoordinates, useSortable, verticalListSortingStrategy } from '@dnd-kit/sortable'
import { CSS } from '@dnd-kit/utilities'
import { useCallback, useEffect, useState, type CSSProperties, type ReactNode } from 'react'

// ref and style go on the row; handleProps on what is dragged: the row
// itself, or its handle (handle). No role: a row holds buttons of its own.
export type Drag = { ref(el: HTMLElement | null): void; style: CSSProperties; handleProps: object; dragging: boolean }

function Item({ id, disabled, handle, children }: { id: number; disabled: boolean; handle: boolean; children(drag: Drag): ReactNode }) {
  const { setNodeRef, setActivatorNodeRef, attributes, listeners, transform, transition, isDragging } = useSortable({ id, disabled })
  // The activator is what takes the keyboard drag: Space or Enter on a button inside the row stays the button's.
  const rowRef = useCallback(
    (el: HTMLElement | null) => {
      setNodeRef(el)
      setActivatorNodeRef(el)
    },
    [setNodeRef, setActivatorNodeRef],
  )
  return children({
    ref: handle ? setNodeRef : rowRef,
    // Rows move only up and down.
    style: { transform: CSS.Translate.toString(transform && { ...transform, x: 0 }), transition, ...(isDragging && { position: 'relative', zIndex: 10 }) },
    handleProps: disabled ? {} : { ...(handle && { ref: setActivatorNodeRef }), ...listeners, tabIndex: 0, 'aria-describedby': attributes['aria-describedby'] },
    dragging: isDragging,
  })
}

// The click that ends a mouse drag must not follow a link in the row:
// dnd-kit only stops that click's propagation.
const noClick = (e: Event) => e.preventDefault()
const allowClick = () => setTimeout(() => window.removeEventListener('click', noClick, true), 50)

// A list whose rows drag up and down: the mouse after a 5 px move, a finger
// after a 300 ms press (a quick swipe still scrolls), the keyboard with
// Space and the arrows. The drop gives onReorder every id in the new order.
// Rows with a negative id (not saved yet) do not drag.
export function SortableList<T>({
  items,
  id,
  onReorder,
  disabled = false,
  handle = false,
  children,
}: {
  items: T[]
  id(t: T): number
  onReorder(ids: number[]): void
  disabled?: boolean
  handle?: boolean
  children(t: T, drag: Drag): ReactNode
}) {
  // A MouseSensor, not a PointerSensor: pointer events also come from a
  // finger, and would start a drag after 5 px instead of the long press.
  const sensors = useSensors(
    useSensor(MouseSensor, { activationConstraint: { distance: 5 } }),
    useSensor(TouchSensor, { activationConstraint: { delay: 300, tolerance: 8 } }),
    useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }),
  )
  const ids = items.map(id)
  // The dropped order shows until items change (to the saved order, or back
  // to the old one), so the row does not jump back while the cache updates.
  const [dropped, setDropped] = useState<{ was: string; ids: number[] } | null>(null)
  if (dropped && dropped.was !== ids.join()) setDropped(null)
  const order = dropped && dropped.was === ids.join() ? dropped.ids : ids
  const byId = new Map(items.map((t) => [id(t), t]))
  // A list that unmounts mid-drag gets no onDragEnd: drop the click guard here too.
  useEffect(() => () => window.removeEventListener('click', noClick, true), [])

  const onDragEnd = ({ active, over }: DragEndEvent) => {
    allowClick()
    if (!over || active.id === over.id) return
    const next = arrayMove(order, order.indexOf(active.id as number), order.indexOf(over.id as number))
    setDropped({ was: ids.join(), ids: next })
    onReorder(next)
  }
  return (
    // The hidden instructions go to <body>, not into the list.
    <DndContext
      sensors={sensors}
      onDragStart={() => window.addEventListener('click', noClick, true)}
      onDragEnd={onDragEnd}
      onDragCancel={allowClick}
      accessibility={{ container: document.body }}
    >
      <SortableContext items={order} strategy={verticalListSortingStrategy}>
        {order.map((i) => (
          <Item key={i} id={i} disabled={disabled || i < 0} handle={handle}>
            {(drag) => children(byId.get(i)!, drag)}
          </Item>
        ))}
      </SortableContext>
    </DndContext>
  )
}
