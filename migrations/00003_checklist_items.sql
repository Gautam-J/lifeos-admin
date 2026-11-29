-- +goose Up
set local lock_timeout = '5s';

create table public.checklist_items (
  id bigint generated always as identity primary key,
  todo_id bigint not null references public.todos on delete cascade,
  title text not null,
  done boolean not null default false,
  done_at timestamptz,
  sort_order double precision not null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);
create index checklist_items_todo_idx on public.checklist_items (todo_id, sort_order);
create trigger touch before update on public.checklist_items
  for each row execute function public.touch_updated_at();
-- No policy: only roles that bypass row security (the owner) see rows.
alter table public.checklist_items enable row level security;

-- The copy keeps only title, done and done_at: refuse an item with anything
-- else, so that dropping the column never loses data.
-- +goose StatementBegin
do $$
declare bad bigint;
begin
  select count(*) into bad
    from public.todos t, jsonb_array_elements(t.checklist) as e(item)
    where jsonb_typeof(e.item) <> 'object'
       or exists (select 1 from jsonb_object_keys(e.item) k where k not in ('title', 'done', 'done_at'));
  if bad > 0 then
    raise exception 'checklist copy: % items are not objects or have keys other than title, done, done_at', bad;
  end if;
end $$;
-- +goose StatementEnd

-- The array position is the order; done_at is a number of Unix seconds.
insert into public.checklist_items (todo_id, title, done, done_at, sort_order)
  select t.id, e.item->>'title', (e.item->>'done')::boolean,
         to_timestamp((e.item->>'done_at')::double precision), e.pos - 1
  from public.todos t, jsonb_array_elements(t.checklist) with ordinality as e(item, pos);

-- +goose StatementBegin
do $$
declare want bigint; got bigint;
begin
  select coalesce(sum(jsonb_array_length(checklist)), 0) into want from public.todos;
  select count(*) into got from public.checklist_items;
  if want <> got then
    raise exception 'checklist copy: % items in JSON, % rows copied', want, got;
  end if;
end $$;
-- +goose StatementEnd

alter table public.todos drop column checklist;

-- +goose Down
set local lock_timeout = '5s';

alter table public.todos add column checklist jsonb not null default '[]'::jsonb;

-- Not an edit by the user: keep updated_at as it is.
alter table public.todos disable trigger touch;
update public.todos t set checklist = c.items
  from (
    select todo_id, jsonb_agg(jsonb_build_object(
        'title', title,
        'done', done,
        -- trim_scale: 1700000000, not 1700000000.000000. timestamptz keeps
        -- microseconds, so values come back rounded to the microsecond.
        'done_at', trim_scale(extract(epoch from done_at))
      ) order by sort_order, id) as items
    from public.checklist_items group by todo_id
  ) c
  where t.id = c.todo_id;
alter table public.todos enable trigger touch;

drop table public.checklist_items;
