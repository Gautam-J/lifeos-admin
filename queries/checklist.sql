-- name: ListChecklist :many
select id, todo_id, title, done, sort_order from public.checklist_items
where todo_id = $1 order by sort_order, id;

-- name: AddChecklistItem :one
insert into public.checklist_items (todo_id, title, sort_order)
values ($1, $2, (select coalesce(max(sort_order), 0) + 1 from public.checklist_items where todo_id = $1))
returning id, todo_id, title, done, sort_order;

-- name: SetChecklistItem :one
update public.checklist_items set
  title = coalesce(sqlc.narg(title), title),
  done = coalesce(sqlc.narg(done), done),
  -- Ticking an item that is already done keeps its done_at.
  done_at = case when sqlc.narg(done)::boolean is null then done_at
                 when sqlc.narg(done)::boolean then coalesce(done_at, sqlc.narg(done_at)::timestamptz)
                 end
where id = sqlc.arg(id)
returning id, todo_id, title, done, sort_order;

-- name: DeleteChecklistItem :execrows
delete from public.checklist_items where id = $1;
