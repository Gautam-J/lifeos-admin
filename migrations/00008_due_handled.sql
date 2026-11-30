-- +goose Up
set local lock_timeout = '5s';

-- A deadline on or before today puts an open to-do in Today, as When = Today,
-- until a When is picked for it. due_handled is the due_on that the When was
-- picked under: while it equals due_on, only start_on puts the to-do in Today.
-- A new deadline differs from it, so the new deadline acts again.
alter table public.todos add column due_handled date;

create or replace function lifeos_admin.list_today(d date) returns setof public.todos
language sql stable security invoker as $$
  select t.* from public.todos t
  where t.status = 'open' and not t.trashed and t.repeat_rule is null
    and (t.start_on <= d or (t.due_on <= d and t.due_handled is distinct from t.due_on))
  order by t.today_order nulls first, t.sort_order, t.created_at, t.id
$$;

-- +goose Down
set local lock_timeout = '5s';

create or replace function lifeos_admin.list_today(d date) returns setof public.todos
language sql stable security invoker as $$
  select t.* from public.todos t
  where t.status = 'open' and not t.trashed and t.repeat_rule is null
    and (t.start_on <= d or t.due_on <= d)
  order by t.today_order nulls first, t.sort_order, t.created_at, t.id
$$;

alter table public.todos drop column due_handled;
