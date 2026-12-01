-- +goose Up
set local lock_timeout = '5s';

-- Two explicit flags; null = not set, never "not". The quadrant follows only
-- when both are set: every branch tests both flags.
alter table public.todos
  add column urgent boolean,
  add column important boolean,
  add column quadrant text generated always as (case
    when urgent is true and important is true then 'do_first'
    when urgent is false and important is true then 'schedule'
    when urgent is true and important is false then 'delegate'
    when urgent is false and important is false then 'delete' end) stored;

-- A quadrant's open to-dos from any list, in Anytime order.
create function lifeos_admin.list_quadrant(q text) returns setof public.todos
language sql stable security invoker as $$
  select t.* from public.todos t
  left join public.projects p on p.id = t.project_id
  where t.status = 'open' and not t.trashed and t.repeat_rule is null and t.quadrant = q
  order by coalesce(t.area_id, p.area_id) nulls first, t.project_id nulls first, t.sort_order, t.id
$$;

-- The Sort queue: Someday is deferred on purpose and stays out. Half-sorted
-- first, then Inbox, then the rest; oldest first in each group.
create function lifeos_admin.list_sort() returns setof public.todos
language sql stable security invoker as $$
  select t.* from public.todos t
  where t.status = 'open' and not t.trashed and t.repeat_rule is null
    and t.list in ('inbox', 'anytime') and t.quadrant is null
  order by case when (t.urgent is null) <> (t.important is null) then 0 when t.list = 'inbox' then 1 else 2 end,
    t.created_at, t.id
$$;

-- +goose Down
set local lock_timeout = '5s';
drop function lifeos_admin.list_sort();
drop function lifeos_admin.list_quadrant(text);
alter table public.todos drop column quadrant, drop column important, drop column urgent;
