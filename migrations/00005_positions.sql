-- +goose Up
set local lock_timeout = '5s';

alter table public.todos add column today_order double precision;
alter table public.areas add column sort_order double precision;
alter table public.projects add column sort_order double precision;

-- Number the existing areas and projects 1..n by name (projects per area). The
-- fill is not an edit by the user: keep updated_at as it is.
alter table public.areas disable trigger touch;
alter table public.projects disable trigger touch;
update public.areas a set sort_order = n.n
  from (select id, row_number() over (order by name, id) as n from public.areas) n
  where a.id = n.id;
update public.projects p set sort_order = n.n
  from (select id, row_number() over (partition by area_id order by name, id) as n from public.projects) n
  where p.id = n.id;
alter table public.areas enable trigger touch;
alter table public.projects enable trigger touch;

create index todos_sort_order_idx on public.todos (sort_order);

-- Every writer's new to-do goes on top. security definer: the Shortcut inserts
-- as anon, and row security would leave it blind to the other rows.
-- +goose StatementBegin
create function lifeos_admin.new_on_top() returns trigger
language plpgsql security definer set search_path = '' as $$
begin
  if new.sort_order is null then
    new.sort_order := coalesce((select min(sort_order) from public.todos), 0) - 1;
  end if;
  return new;
end $$;
-- +goose StatementEnd
revoke execute on function lifeos_admin.new_on_top() from public, anon, authenticated;

create trigger todos_new_on_top before insert on public.todos
  for each row execute function lifeos_admin.new_on_top();

create or replace function lifeos_admin.list_today(d date) returns setof public.todos
language sql stable security invoker as $$
  select t.* from public.todos t
  where t.status = 'open' and not t.trashed and t.repeat_rule is null
    and (t.start_on <= d or t.due_on <= d)
  order by t.today_order nulls first, t.sort_order, t.created_at, t.id
$$;

grant update (sort_order) on public.areas, public.projects to lifeos_admin;

-- +goose Down
set local lock_timeout = '5s';

-- The columns are dropped below, and their grants with them.
create or replace function lifeos_admin.list_today(d date) returns setof public.todos
language sql stable security invoker as $$
  select t.* from public.todos t
  where t.status = 'open' and not t.trashed and t.repeat_rule is null
    and (t.start_on <= d or t.due_on <= d)
  order by t.sort_order, t.created_at, t.id
$$;

drop trigger todos_new_on_top on public.todos;
drop function lifeos_admin.new_on_top();
drop index public.todos_sort_order_idx;
alter table public.projects drop column sort_order;
alter table public.areas drop column sort_order;
alter table public.todos drop column today_order;
