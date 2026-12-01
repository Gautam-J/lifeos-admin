-- +goose Up
-- To-do write rules in one place: the Go API and Claude (Supabase MCP) both
-- call todo_act and todo_new. apply and new_todo are pure (no table reads,
-- no writes, no clock: at is the only time input), so the shared fixture
-- testdata/actions.json tests them as it tests the TypeScript twin.
-- A bad action or target raises 22023; an unknown id raises P0002.

-- +goose StatementBegin
create function lifeos_admin.clean_title(s text) returns text language plpgsql immutable as $$
declare
  -- Go unicode.IsSpace plus U+FEFF, listed: the meaning of \s depends on the locale.
  ws constant text := E'[\\t\\n\\x0b\\f\\r \\u0085\\u00a0\\u1680\\u2000-\\u200a\\u2028\\u2029\\u202f\\u205f\\u3000\\ufeff]';
  r text := regexp_replace(regexp_replace(coalesce(s, ''), '^' || ws || '+', ''), ws || '+$', '');
begin
  if r = '' then
    raise exception using errcode = '22023', message = 'title is empty';
  end if;
  return r;
end $$;
-- +goose StatementEnd

-- +goose StatementBegin
create function lifeos_admin.date_arg(d jsonb) returns date language plpgsql immutable as $$
begin
  if d is null or jsonb_typeof(d) <> 'string' then
    raise exception using errcode = '22023', message = 'date is missing';
  end if;
  if d #>> '{}' !~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' then
    raise exception using errcode = '22023', message = format('date %s is not YYYY-MM-DD', d);
  end if;
  return (d #>> '{}')::date;
exception when datetime_field_overflow or invalid_datetime_format then
  raise exception using errcode = '22023', message = format('date %s is not YYYY-MM-DD', d);
end $$;
-- +goose StatementEnd

-- +goose StatementBegin
create function lifeos_admin.id_arg(v jsonb, what text) returns bigint language plpgsql immutable as $$
declare n bigint;
begin
  if v is not null and jsonb_typeof(v) = 'number' then
    begin
      n := (v #>> '{}')::bigint;
    exception when invalid_text_representation or numeric_value_out_of_range then
      n := null;
    end;
  end if;
  if n is null or n <= 0 then
    raise exception using errcode = '22023', message = format('%s needs an id', what);
  end if;
  return n;
end $$;
-- +goose StatementEnd

-- +goose StatementBegin
create function lifeos_admin.flag_arg(v jsonb, what text) returns boolean language plpgsql immutable as $$
begin
  if jsonb_typeof(v) = 'null' then
    return null;
  elsif jsonb_typeof(v) = 'boolean' then
    return v::boolean;
  end if;
  raise exception using errcode = '22023', message = format('%s must be true, false or null', what);
end $$;
-- +goose StatementEnd

-- apply returns t after action a (Go Apply, before migration 00015).
-- +goose StatementBegin
create function lifeos_admin.apply(t public.todos, a jsonb, at timestamptz) returns public.todos language plpgsql immutable as $$
declare
  today constant date := (at at time zone 'Asia/Kolkata')::date;
  start date := t.start_on;
  due date := t.due_on;
  d date;
  kind text := a ->> 'kind';
  status text;
begin
  if a is null or jsonb_typeof(a) <> 'object' then
    raise exception using errcode = '22023', message = 'an action is a JSON object';
  end if;
  case a ->> 'type'
  when 'title' then
    if jsonb_typeof(a -> 'value') is distinct from 'string' then
      raise exception using errcode = '22023', message = 'title is missing';
    end if;
    t.title := lifeos_admin.clean_title(a ->> 'value');
  when 'notes' then
    if jsonb_typeof(a -> 'value') is distinct from 'string' then
      raise exception using errcode = '22023', message = 'notes are missing';
    end if;
    t.notes := a ->> 'value';
  when 'when' then
    if kind in ('today', 'date') then
      d := case when kind = 'date' then lifeos_admin.date_arg(a -> 'date') else today end;
      if t.remind_at is not null and d < today then -- a reminder cannot sit on a past day
        d := today;
      end if;
      t.start_on := d;
      t.list := 'anytime';
      if t.remind_at is not null then -- ruling R25: the reminder moves with the day, at its time of day in IST
        t.remind_at := (d + (t.remind_at at time zone 'Asia/Kolkata')::time) at time zone 'Asia/Kolkata';
      end if;
    elsif kind = 'someday' then
      t.list := 'someday';
      t.start_on := null;
      t.remind_at := null;
    elsif kind = 'clear' then
      t.start_on := null;
      t.remind_at := null;
    else
      raise exception using errcode = '22023', message = format('when kind %s', coalesce(kind, 'is missing'));
    end if;
    if t.due_on is not null and t.due_on <= today then -- a picked When ends the deadline's pull into Today
      t.due_handled := t.due_on;
    end if;
  when 'remind' then
    if jsonb_typeof(a -> 'time') is null or jsonb_typeof(a -> 'time') = 'null' then
      t.remind_at := null;
    else
      if jsonb_typeof(a -> 'time') <> 'string' or (a ->> 'time') !~ '^([01][0-9]|2[0-3]):[0-5][0-9]$' then
        raise exception using errcode = '22023', message = format('time %s is not HH:MM', a -> 'time');
      end if;
      d := today;
      if t.start_on is not null and t.start_on > d then -- an overdue to-do's reminder goes on today
        d := t.start_on;
      end if;
      t.remind_at := (d + (a ->> 'time')::time) at time zone 'Asia/Kolkata';
      t.start_on := d;
      t.list := 'anytime'; -- a reminder needs a date, so inbox and someday become scheduled
    end if;
  when 'deadline' then
    d := case when jsonb_typeof(a -> 'date') is null or jsonb_typeof(a -> 'date') = 'null' then null else lifeos_admin.date_arg(a -> 'date') end;
    if d is distinct from t.due_on then -- a new deadline is not handled yet
      t.due_handled := null;
    end if;
    t.due_on := d;
  when 'move' then
    case a ->> 'to'
    when 'inbox' then
      t.area_id := null; t.project_id := null; t.list := 'inbox'; t.start_on := null; t.remind_at := null;
    when 'none' then
      t.area_id := null; t.project_id := null;
    when 'area', 'project' then
      t.area_id := null; t.project_id := null;
      if a ->> 'to' = 'area' then
        t.area_id := lifeos_admin.id_arg(a -> 'id', 'move to area');
      else
        t.project_id := lifeos_admin.id_arg(a -> 'id', 'move to project');
      end if;
      if t.list = 'inbox' then
        t.list := 'anytime';
      end if;
    else
      raise exception using errcode = '22023', message = format('move target %s', coalesce(a ->> 'to', 'is missing'));
    end case;
  when 'complete', 'cancel' then
    status := case a ->> 'type' when 'complete' then 'done' else 'canceled' end;
    if not (t.status = status and t.done_at is not null) then -- already so: keep the original done_at
      t.status := status;
      t.done_at := at;
    end if;
  when 'reopen' then
    t.status := 'open';
    t.done_at := null;
  when 'flags' then
    if not (a ? 'urgent' or a ? 'important') then
      raise exception using errcode = '22023', message = 'flags needs urgent or important';
    end if;
    if a ? 'urgent' then
      t.urgent := lifeos_admin.flag_arg(a -> 'urgent', 'urgent');
    end if;
    if a ? 'important' then
      t.important := lifeos_admin.flag_arg(a -> 'important', 'important');
    end if;
    t.quadrant := case
      when t.urgent is null or t.important is null then null
      when t.urgent and t.important then 'do_first'
      when t.important then 'schedule'
      when t.urgent then 'delegate'
      else 'delete' end;
    if t.quadrant is not null and t.list = 'inbox' then -- a sorted to-do leaves the Inbox
      t.list := 'anytime';
    end if;
  when 'seen' then
    t.seen_on := today;
  when 'trash' then
    t.trashed := true;
  when 'restore' then
    t.trashed := false;
  else
    raise exception using errcode = '22023', message = format('action type %s', coalesce(a ->> 'type', 'is missing'));
  end case;
  if start is distinct from t.start_on then
    t.today_order := null; -- a new day gives it a new place in Today
  end if;
  if start is distinct from t.start_on or due is distinct from t.due_on then -- the person picked the day, so saw it
    t.seen_on := today;
  end if;
  return t;
end $$;
-- +goose StatementEnd

-- new_todo returns the to-do that "+" creates in target (Go New, before 00015). id is null.
-- +goose StatementBegin
create function lifeos_admin.new_todo(title text, notes text, target jsonb, at timestamptz) returns public.todos language plpgsql immutable as $$
declare
  t public.todos;
  today constant date := (at at time zone 'Asia/Kolkata')::date;
begin
  t.title := lifeos_admin.clean_title(title);
  t.notes := coalesce(notes, '');
  t.list := 'anytime';
  t.status := 'open';
  t.trashed := false;
  t.created_at := at;
  case target ->> 'kind'
  when 'inbox' then t.list := 'inbox';
  when 'today' then t.start_on := today; t.seen_on := today;
  when 'anytime' then null;
  when 'someday' then t.list := 'someday';
  when 'area' then t.area_id := lifeos_admin.id_arg(target -> 'id', 'area target');
  when 'project' then t.project_id := lifeos_admin.id_arg(target -> 'id', 'project target');
  else
    raise exception using errcode = '22023', message = format('target %s', coalesce(target ->> 'kind', 'is missing'));
  end case;
  return t;
end $$;
-- +goose StatementEnd

-- One action object or a non-empty array of them.
-- +goose StatementBegin
create function lifeos_admin.action_list(actions jsonb) returns jsonb language plpgsql immutable as $$
begin
  if jsonb_typeof(actions) = 'object' then
    return jsonb_build_array(actions);
  elsif jsonb_typeof(actions) = 'array' and jsonb_array_length(actions) > 0 then
    return actions;
  end if;
  raise exception using errcode = '22023', message = 'actions: one action object or a non-empty array of them';
end $$;
-- +goose StatementEnd

-- todo_act applies actions in order to to-do id and returns the stored row.
-- A repeat template takes only title, notes, move and flags (the rule date is its own).
-- +goose StatementBegin
create function lifeos_admin.todo_act(id bigint, actions jsonb, at timestamptz default now()) returns setof public.todos language plpgsql as $$
declare
  t public.todos;
  a jsonb;
  list constant jsonb := lifeos_admin.action_list(actions);
begin
  at := coalesce(at, now()); -- an explicit null means now, as the default
  select * into t from public.todos where todos.id = todo_act.id for update;
  if not found then
    raise exception using errcode = 'P0002', message = format('to-do %s not found', todo_act.id);
  end if;
  for a in select jsonb_array_elements(list) loop
    if t.repeat_rule is not null and coalesce(a ->> 'type', '') not in ('title', 'notes', 'move', 'flags') then
      raise exception using errcode = '22023', message = format('a repeat template takes only title, notes, move and flags, not %s', coalesce(a ->> 'type', 'an action without type'));
    end if;
    t := lifeos_admin.apply(t, a, at);
  end loop;
  update public.todos set
    title = t.title, notes = t.notes, list = t.list, status = t.status, area_id = t.area_id, project_id = t.project_id,
    start_on = t.start_on, due_on = t.due_on, due_handled = t.due_handled, remind_at = t.remind_at, done_at = t.done_at,
    trashed = t.trashed, today_order = t.today_order, urgent = t.urgent, important = t.important, seen_on = t.seen_on
  where todos.id = t.id;
  return query select * from public.todos where todos.id = t.id; -- triggers may have changed it
end $$;
-- +goose StatementEnd

-- todo_new creates a to-do in target, applies actions in order and returns the
-- stored row. seen_on stays as new_todo made it (today only for target
-- today), so a to-do made for a later day gets the new dot on that day.
-- +goose StatementBegin
create function lifeos_admin.todo_new(title text, notes text default '', target jsonb default '{"kind":"inbox"}',
  actions jsonb default '[]', at timestamptz default now(), source text default 'lifeos-admin') returns setof public.todos language plpgsql as $$
declare
  t public.todos;
  seen date;
  a jsonb;
  new_id bigint;
begin
  at := coalesce(at, now()); -- an explicit null means now, as the default
  t := lifeos_admin.new_todo(title, notes, target, at);
  seen := t.seen_on;
  if actions is not null and actions <> '[]'::jsonb then
    for a in select jsonb_array_elements(lifeos_admin.action_list(actions)) loop
      t := lifeos_admin.apply(t, a, at);
    end loop;
  end if;
  insert into public.todos (title, notes, status, list, area_id, project_id, start_on, due_on, due_handled, remind_at,
    done_at, trashed, urgent, important, seen_on, source)
  values (t.title, t.notes, t.status, t.list, t.area_id, t.project_id, t.start_on, t.due_on, t.due_handled, t.remind_at,
    t.done_at, t.trashed, t.urgent, t.important, seen, coalesce(todo_new.source, 'lifeos-admin'))
  returning todos.id into new_id;
  return query select * from public.todos where todos.id = new_id;
end $$;
-- +goose StatementEnd

-- New functions are executable by public until revoked (as 00013).
revoke execute on function lifeos_admin.clean_title(text), lifeos_admin.date_arg(jsonb), lifeos_admin.id_arg(jsonb, text),
  lifeos_admin.flag_arg(jsonb, text), lifeos_admin.apply(public.todos, jsonb, timestamptz),
  lifeos_admin.new_todo(text, text, jsonb, timestamptz), lifeos_admin.action_list(jsonb),
  lifeos_admin.todo_act(bigint, jsonb, timestamptz), lifeos_admin.todo_new(text, text, jsonb, jsonb, timestamptz, text)
  from public, anon, authenticated;
grant execute on function lifeos_admin.clean_title(text), lifeos_admin.date_arg(jsonb), lifeos_admin.id_arg(jsonb, text),
  lifeos_admin.flag_arg(jsonb, text), lifeos_admin.apply(public.todos, jsonb, timestamptz),
  lifeos_admin.new_todo(text, text, jsonb, timestamptz), lifeos_admin.action_list(jsonb),
  lifeos_admin.todo_act(bigint, jsonb, timestamptz), lifeos_admin.todo_new(text, text, jsonb, jsonb, timestamptz, text)
  to lifeos_admin, postgres;

-- +goose Down
drop function lifeos_admin.todo_new(text, text, jsonb, jsonb, timestamptz, text);
drop function lifeos_admin.todo_act(bigint, jsonb, timestamptz);
drop function lifeos_admin.action_list(jsonb);
drop function lifeos_admin.new_todo(text, text, jsonb, timestamptz);
drop function lifeos_admin.apply(public.todos, jsonb, timestamptz);
drop function lifeos_admin.flag_arg(jsonb, text);
drop function lifeos_admin.id_arg(jsonb, text);
drop function lifeos_admin.date_arg(jsonb);
drop function lifeos_admin.clean_title(text);
