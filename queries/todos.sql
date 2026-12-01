-- name: InsertTodo :one
insert into public.todos (title, notes, list, status, area_id, project_id, start_on, seen_on, source)
values ($1, $2, $3, 'open', $4, $5, sqlc.narg(start_on)::text::date, sqlc.narg(seen_on)::text::date, 'lifeos-admin')
returning id;

-- name: UpdateTodo :exec
update public.todos set
  title = $2, notes = $3, list = $4, status = $5, area_id = $6, project_id = $7,
  start_on = sqlc.narg(start_on)::text::date, due_on = sqlc.narg(due_on)::text::date,
  due_handled = sqlc.narg(due_handled)::text::date,
  remind_at = $8, done_at = $9, trashed = $10, today_order = $11,
  urgent = sqlc.narg(urgent)::boolean, important = sqlc.narg(important)::boolean,
  seen_on = sqlc.narg(seen_on)::text::date
where id = $1;
