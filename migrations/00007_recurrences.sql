-- +goose Up
set local lock_timeout = '5s';

-- The rule of a repeat template (a to-do with repeat_rule is not null).
-- The checks are the shapes of internal/repeats.Rule.Validate. A check that
-- is null passes, so each branch is coalesced to false.
create table public.recurrences (
  todo_id     bigint primary key references public.todos on delete cascade,
  unit        text not null check (unit in ('day', 'week', 'month', 'year')),
  every       smallint not null check (every between 1 and 30),
  weekdays    smallint[],   -- 0 = Sunday … 6; week: 1–7 days; month with nth: 1 day
  month_day   smallint,     -- 1–31, or -1 = the last day (month); 1–31 (year)
  nth         smallint,     -- 1–4, or -1 = last (month only, with one weekday)
  month       smallint,     -- 1–12 (year only)
  anchor_on   date not null, -- an occurrence; the phase of "every N" counts from it
  next_on     date not null, -- the day of the next copy
  remind_time time,          -- IST time of each copy's reminder
  paused      boolean not null default false,
  source      text not null default 'lifeos-admin',
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now(),
  constraint recurrences_shape check (coalesce(case unit
    when 'day' then weekdays is null and month_day is null and nth is null and month is null
    when 'week' then cardinality(weekdays) between 1 and 7 and weekdays <@ '{0,1,2,3,4,5,6}'
      and month_day is null and nth is null and month is null
    when 'month' then month is null and (
      ((month_day between 1 and 31 or month_day = -1) and nth is null and weekdays is null)
      or ((nth between 1 and 4 or nth = -1) and cardinality(weekdays) = 1 and weekdays <@ '{0,1,2,3,4,5,6}'
        and month_day is null))
    when 'year' then month between 1 and 12 and month_day between 1 and 31 and weekdays is null and nth is null
  end, false))
);

-- A copy of a template. A template deleted by Claude's SQL leaves its copies.
alter table public.todos add column repeat_of bigint references public.todos on delete set null;
create index todos_repeat_of_idx on public.todos (repeat_of);

create trigger touch before update on public.recurrences
  for each row execute function public.touch_updated_at();

-- notify_change reads new.id, and recurrences has none: its id is the template's.
-- +goose StatementBegin
create function lifeos_admin.notify_recurrence() returns trigger
language plpgsql as $$
begin
  perform pg_notify('lifeos_changes', json_build_object(
    'table', 'recurrences',
    'id', case when tg_op = 'DELETE' then old.todo_id else new.todo_id end,
    'op', tg_op)::text);
  return null;
end $$;
-- +goose StatementEnd
revoke execute on function lifeos_admin.notify_recurrence() from public, anon, authenticated;

create trigger notify_change after insert or update or delete on public.recurrences
  for each row execute function lifeos_admin.notify_recurrence();

alter table public.recurrences enable row level security;
create policy lifeos_admin_all on public.recurrences for all to lifeos_admin using (true) with check (true);
revoke all on public.recurrences from anon, authenticated;
grant select, insert, update on public.recurrences to lifeos_admin;

create view public.v_repeats with (security_invoker = true) as
  select t.id, t.title, t.area_id, t.project_id, r.unit, r.every, r.weekdays, r.month_day, r.nth, r.month,
    r.next_on, r.remind_time, r.paused
  from public.todos t join public.recurrences r on r.todo_id = t.id
  where t.repeat_rule is not null and not t.trashed;
revoke all on public.v_repeats from anon, authenticated;
grant select on public.v_repeats, public.recurrences to postgres;

-- +goose Down
set local lock_timeout = '5s';

drop view public.v_repeats;
drop table public.recurrences;
drop function lifeos_admin.notify_recurrence();
drop index public.todos_repeat_of_idx;
alter table public.todos drop column repeat_of;
