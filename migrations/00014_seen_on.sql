-- +goose Up
set local lock_timeout = '5s';

-- The day the person last saw this to-do. A to-do whose day in Today is d
-- is "new" (a yellow dot) while seen_on is null or before d.
alter table public.todos add column seen_on date;

-- +goose Down
set local lock_timeout = '5s';

alter table public.todos drop column seen_on;
