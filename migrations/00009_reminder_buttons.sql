-- +goose Up
set local lock_timeout = '5s';

-- The send clears remind_at and keeps notified_at, so clearing remind_at no
-- longer clears notified_at. A new remind_at, or a new When (start_on) or
-- list, does: the to-do is arranged again, so it may be reminded again. So
-- does a new status, so a Done link stays dead after Done and reopen.
-- +goose StatementBegin
create or replace function lifeos_admin.clear_notified_on_remind_change() returns trigger
language plpgsql as $$
begin
  if (new.remind_at is not null and new.remind_at is distinct from old.remind_at)
     or new.start_on is distinct from old.start_on
     or new.list is distinct from old.list
     or new.status is distinct from old.status then
    new.notified_at := null;
  end if;
  return new;
end $$;
-- +goose StatementEnd

-- Reminders that were sent before this lose their time too. Not an edit by
-- the user, so updated_at stays.
alter table public.todos disable trigger touch;
update public.todos set remind_at = null where notified_at is not null and remind_at is not null;
alter table public.todos enable trigger touch;

-- +goose Down
set local lock_timeout = '5s';

-- The backfill is not undone: the cleared remind_at values are gone.
-- +goose StatementBegin
create or replace function lifeos_admin.clear_notified_on_remind_change() returns trigger
language plpgsql as $$
begin
  if new.remind_at is distinct from old.remind_at then
    new.notified_at := null;
  end if;
  return new;
end $$;
-- +goose StatementEnd
