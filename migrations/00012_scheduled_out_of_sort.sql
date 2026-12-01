-- +goose Up
-- A to-do with a When date is decided already (Gautam): Sort leaves it out,
-- and so does Schedule. The other quadrants still show it.
-- +goose StatementBegin
create or replace function lifeos_admin.list_quadrant(q text) returns setof public.todos
language sql stable security invoker as $$
  select t.* from public.todos t
  left join public.projects p on p.id = t.project_id
  where t.status = 'open' and not t.trashed and t.repeat_rule is null and t.quadrant = q
    and not (q = 'schedule' and t.start_on is not null)
  order by coalesce(t.area_id, p.area_id) nulls first, t.project_id nulls first, t.sort_order, t.id
$$;
-- +goose StatementEnd

-- +goose StatementBegin
create or replace function lifeos_admin.list_sort() returns setof public.todos
language sql stable security invoker as $$
  select t.* from public.todos t
  where t.status = 'open' and not t.trashed and t.repeat_rule is null
    and t.list in ('inbox', 'anytime') and t.start_on is null and t.quadrant is null
  order by case when (t.urgent is null) <> (t.important is null) then 0 when t.list = 'inbox' then 1 else 2 end,
    t.created_at, t.id
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
create or replace function lifeos_admin.list_quadrant(q text) returns setof public.todos
language sql stable security invoker as $$
  select t.* from public.todos t
  left join public.projects p on p.id = t.project_id
  where t.status = 'open' and not t.trashed and t.repeat_rule is null and t.quadrant = q
  order by coalesce(t.area_id, p.area_id) nulls first, t.project_id nulls first, t.sort_order, t.id
$$;
-- +goose StatementEnd

-- +goose StatementBegin
create or replace function lifeos_admin.list_sort() returns setof public.todos
language sql stable security invoker as $$
  select t.* from public.todos t
  where t.status = 'open' and not t.trashed and t.repeat_rule is null
    and t.list in ('inbox', 'anytime') and t.quadrant is null
  order by case when (t.urgent is null) <> (t.important is null) then 0 when t.list = 'inbox' then 1 else 2 end,
    t.created_at, t.id
$$;
-- +goose StatementEnd
