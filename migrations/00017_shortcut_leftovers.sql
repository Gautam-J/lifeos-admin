-- +goose Up
-- The old Supabase REST Shortcut is gone (1 Dec): the iPhone Shortcut now
-- calls the lifeos-admin API. Its leftovers go: the 'shortcut' default of
-- source becomes 'unknown' (the app and the skill always name the writer, so
-- the default marks only a writer that did not), and its anon policies. v_repeats shows only open repeats, like the app.
-- The test database has only areas, projects and todos, so each step skips
-- a table that is not there.
set local lock_timeout = '5s';

-- +goose StatementBegin
do $$
declare
  tbl text;
  pol record;
begin
  foreach tbl in array array['areas', 'projects', 'todos', 'habits', 'habit_logs', 'people', 'places', 'media',
      'quotes', 'bookmarks', 'courses', 'subscriptions'] loop
    if to_regclass('public.' || tbl) is not null then
      execute format('alter table public.%I alter column source set default %L', tbl, 'unknown');
    end if;
  end loop;
  for pol in select tablename, policyname from pg_policies
      where schemaname = 'public' and policyname in ('phone_insert', 'phone_read') loop
    execute format('drop policy %I on public.%I', pol.policyname, pol.tablename);
  end loop;
end
$$;
-- +goose StatementEnd

create or replace view public.v_repeats with (security_invoker = true) as
  select t.id, t.title, t.area_id, t.project_id, r.unit, r.every, r.weekdays, r.month_day, r.nth, r.month,
    r.next_on, r.remind_time, r.paused
  from public.todos t join public.recurrences r on r.todo_id = t.id
  where t.repeat_rule is not null and t.status = 'open' and not t.trashed;

-- +goose Down
set local lock_timeout = '5s';

create or replace view public.v_repeats with (security_invoker = true) as
  select t.id, t.title, t.area_id, t.project_id, r.unit, r.every, r.weekdays, r.month_day, r.nth, r.month,
    r.next_on, r.remind_time, r.paused
  from public.todos t join public.recurrences r on r.todo_id = t.id
  where t.repeat_rule is not null and not t.trashed;

-- +goose StatementBegin
do $$
declare
  tbl text;
begin
  foreach tbl in array array['areas', 'projects', 'todos', 'habits', 'habit_logs', 'people', 'places', 'media',
      'quotes', 'bookmarks', 'courses', 'subscriptions'] loop
    if to_regclass('public.' || tbl) is not null then
      execute format('alter table public.%I alter column source set default %L', tbl, 'shortcut');
    end if;
  end loop;
  if to_regclass('public.todos') is not null then
    create policy phone_insert on public.todos for insert to anon with check (true);
  end if;
  if to_regclass('public.habit_logs') is not null then
    create policy phone_insert on public.habit_logs for insert to anon with check (true);
  end if;
  if to_regclass('public.habits') is not null then
    create policy phone_read on public.habits for select to anon using (true);
  end if;
end
$$;
-- +goose StatementEnd
