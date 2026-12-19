-- +goose Up
-- The habit tracker (docs/superpowers/specs/2026-12-19-lifeos-admin-habits-design.md).
-- public.habits and public.habit_logs exist since before the app; the app
-- gets rights on them here. It never deletes a habit (Archive sets active =
-- false), but it deletes a log to clear a day. Each change notifies the app,
-- so an open screen refreshes when Claude logs a habit.
set local lock_timeout = '5s';

grant select, insert, update on public.habits to lifeos_admin;
grant select, insert, update, delete on public.habit_logs to lifeos_admin;
grant usage on sequence public.habits_id_seq, public.habit_logs_id_seq to lifeos_admin;

create policy lifeos_admin_all on public.habits for all to lifeos_admin using (true) with check (true);
create policy lifeos_admin_all on public.habit_logs for all to lifeos_admin using (true) with check (true);

create trigger notify_change after insert or update or delete on public.habits
  for each row execute function lifeos_admin.notify_change();
create trigger notify_change after insert or update or delete on public.habit_logs
  for each row execute function lifeos_admin.notify_change();

-- +goose Down
set local lock_timeout = '5s';

drop trigger notify_change on public.habit_logs;
drop trigger notify_change on public.habits;

drop policy lifeos_admin_all on public.habit_logs;
drop policy lifeos_admin_all on public.habits;

revoke all on sequence public.habits_id_seq, public.habit_logs_id_seq from lifeos_admin;
revoke all on public.habit_logs, public.habits from lifeos_admin;
