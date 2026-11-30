-- name: ListAreas :many
select id, name, coalesce(emoji, '')::text as emoji from public.areas where not trashed order by sort_order, name, id;

-- name: GetArea :one
select id, name, coalesce(emoji, '')::text as emoji from public.areas where id = $1 and not trashed;

-- name: ListActiveProjects :many
select id, name, area_id, status::text as status from public.projects
where status = 'active' and not trashed order by sort_order, name, id;

-- name: ListOtherProjects :many
select id, name, area_id, status::text as status from public.projects
where status in ('done', 'canceled') and not trashed order by sort_order, name, id;

-- name: GetProject :one
select id, name, area_id, coalesce(status, '')::text as status from public.projects where id = $1 and not trashed;

-- name: CountToday :one
select count(*)::int from lifeos_admin.list_today(sqlc.arg(today)::text::date);

-- name: CountInbox :one
select count(*)::int from lifeos_admin.list_inbox();
