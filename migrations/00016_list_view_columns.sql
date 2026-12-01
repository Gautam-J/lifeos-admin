-- +goose Up
-- The list views are select * of functions that return todos rows, and
-- Postgres fixed their column list in 00004. Made again, they carry every
-- todos column (due_handled, urgent, important, quadrant, seen_on, today_order,
-- repeat_of ...). New columns go at the end, so grants and readers stay as they
-- are. migrations/views_test.go fails when a later todos column is missing.
create or replace view public.v_inbox with (security_invoker = true) as select * from lifeos_admin.list_inbox();
create or replace view public.v_today with (security_invoker = true) as select * from lifeos_admin.list_today(lifeos_admin.today());
create or replace view public.v_upcoming with (security_invoker = true) as select * from lifeos_admin.list_upcoming(lifeos_admin.today());
create or replace view public.v_anytime with (security_invoker = true) as select * from lifeos_admin.list_anytime(lifeos_admin.today());
create or replace view public.v_someday with (security_invoker = true) as select * from lifeos_admin.list_someday();
create or replace view public.v_logbook with (security_invoker = true) as select * from lifeos_admin.list_logbook(200, 0);

-- +goose Down
-- A view cannot lose columns in place: drop and make them with the 00004 list.
drop view public.v_inbox, public.v_today, public.v_upcoming, public.v_anytime, public.v_someday, public.v_logbook;
create view public.v_inbox with (security_invoker = true) as select id, title, notes, status, area_id, project_id, heading, tags, start_on, due_on, done_at, repeat_rule, trashed, created_at, updated_at, source, source_key, attrs, list, sort_order, remind_at, notified_at, search from lifeos_admin.list_inbox();
create view public.v_today with (security_invoker = true) as select id, title, notes, status, area_id, project_id, heading, tags, start_on, due_on, done_at, repeat_rule, trashed, created_at, updated_at, source, source_key, attrs, list, sort_order, remind_at, notified_at, search from lifeos_admin.list_today(lifeos_admin.today());
create view public.v_upcoming with (security_invoker = true) as select id, title, notes, status, area_id, project_id, heading, tags, start_on, due_on, done_at, repeat_rule, trashed, created_at, updated_at, source, source_key, attrs, list, sort_order, remind_at, notified_at, search from lifeos_admin.list_upcoming(lifeos_admin.today());
create view public.v_anytime with (security_invoker = true) as select id, title, notes, status, area_id, project_id, heading, tags, start_on, due_on, done_at, repeat_rule, trashed, created_at, updated_at, source, source_key, attrs, list, sort_order, remind_at, notified_at, search from lifeos_admin.list_anytime(lifeos_admin.today());
create view public.v_someday with (security_invoker = true) as select id, title, notes, status, area_id, project_id, heading, tags, start_on, due_on, done_at, repeat_rule, trashed, created_at, updated_at, source, source_key, attrs, list, sort_order, remind_at, notified_at, search from lifeos_admin.list_someday();
create view public.v_logbook with (security_invoker = true) as select id, title, notes, status, area_id, project_id, heading, tags, start_on, due_on, done_at, repeat_rule, trashed, created_at, updated_at, source, source_key, attrs, list, sort_order, remind_at, notified_at, search from lifeos_admin.list_logbook(200, 0);
revoke all on public.v_inbox, public.v_today, public.v_upcoming, public.v_anytime, public.v_someday, public.v_logbook
  from anon, authenticated;
