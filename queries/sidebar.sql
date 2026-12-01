-- name: ListAreas :many
select id, name, icon, icon_color from public.areas where not trashed order by sort_order, name, id;

-- name: GetArea :one
select id, name, icon, icon_color from public.areas where id = $1 and not trashed;

-- name: ListActiveProjects :many
select id, name, area_id, status::text as status, icon, icon_color from public.projects
where status = 'active' and not trashed order by sort_order, name, id;

-- name: ListOtherProjects :many
select id, name, area_id, status::text as status, icon, icon_color from public.projects
where status in ('done', 'canceled') and not trashed order by sort_order, name, id;

-- name: GetProject :one
select id, name, area_id, coalesce(status, '')::text as status, icon, icon_color from public.projects where id = $1 and not trashed;

-- name: CountToday :one
select count(*)::int from lifeos_admin.list_today(sqlc.arg(today)::text::date);

-- name: CountInbox :one
select count(*)::int from lifeos_admin.list_inbox();

-- name: CountSort :one
select count(*)::int from lifeos_admin.list_sort();

-- name: CountDoneToday :one
select count(*)::int from public.todos
where status = 'done' and not trashed and (done_at at time zone 'Asia/Kolkata')::date = sqlc.arg(today)::text::date;
