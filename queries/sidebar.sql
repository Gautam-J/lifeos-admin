-- name: ListAreas :many
select id, name, coalesce(emoji, '')::text as emoji from public.areas order by sort_order, name, id;

-- name: GetArea :one
select id, name, coalesce(emoji, '')::text as emoji from public.areas where id = $1;

-- name: ListActiveProjects :many
select id, name, area_id, status::text as status from public.projects
where status = 'active' order by sort_order, name, id;

-- name: ListOtherProjects :many
select id, name, area_id, status::text as status from public.projects
where status in ('done', 'canceled') order by sort_order, name, id;

-- name: GetProject :one
select id, name, area_id, coalesce(status, '')::text as status from public.projects where id = $1;

-- name: CountToday :one
select count(*)::int from lifeos_admin.list_today(sqlc.arg(today)::text::date);

-- name: CountInbox :one
select count(*)::int from lifeos_admin.list_inbox();
