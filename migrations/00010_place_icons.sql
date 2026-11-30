-- +goose Up
set local lock_timeout = '5s';

-- An area or a project has an icon (a lucide name) and a colour. Both are
-- null until the user picks one.
alter table public.areas
  add column icon text,
  add column icon_color text,
  add constraint areas_icon_check check (icon ~ '^[a-z0-9-]{1,40}$'),
  add constraint areas_icon_color_check check (icon_color in ('red','orange','yellow','green','aqua','blue','purple','grey'));
alter table public.projects
  add column icon text,
  add column icon_color text,
  add constraint projects_icon_check check (icon ~ '^[a-z0-9-]{1,40}$'),
  add constraint projects_icon_color_check check (icon_color in ('red','orange','yellow','green','aqua','blue','purple','grey'));

-- The names carried their icon as a leading emoji. Map it, then strip it.
-- An emoji that is not in the map gets no icon but is stripped all the same.
-- Not an edit by the user, so updated_at stays.
alter table public.areas disable trigger touch;
alter table public.projects disable trigger touch;

with m(prefix, icon, color) as (values
  ('⏳','hourglass','yellow'), ('♟️','crown','purple'), ('🍿','popcorn','red'),
  ('🎸','guitar','orange'), ('🏍️','motorbike','red'), ('🏠','house','aqua'),
  ('👨‍💻','user','blue'), ('💪','heart-pulse','red'), ('💰','wallet','green'),
  ('💻','code','blue'), ('💾','cpu','aqua'), ('📈','trending-up','green'),
  ('📚','book-open','yellow'), ('🟣','circle','purple'), ('🎓','graduation-cap','yellow'),
  ('📖','book-open','orange'), ('🟢','circle','green'))
update public.areas a set icon = m.icon, icon_color = m.color
from m where a.name like m.prefix || ' %';

with m(prefix, icon, color) as (values
  ('⏳','hourglass','yellow'), ('♟️','crown','purple'), ('🍿','popcorn','red'),
  ('🎸','guitar','orange'), ('🏍️','motorbike','red'), ('🏠','house','aqua'),
  ('👨‍💻','user','blue'), ('💪','heart-pulse','red'), ('💰','wallet','green'),
  ('💻','code','blue'), ('💾','cpu','aqua'), ('📈','trending-up','green'),
  ('📚','book-open','yellow'), ('🟣','circle','purple'), ('🎓','graduation-cap','yellow'),
  ('📖','book-open','orange'), ('🟢','circle','green'))
update public.projects p set icon = m.icon, icon_color = m.color
from m where p.name like m.prefix || ' %';

update public.areas set name = regexp_replace(name, '^[^[:alnum:][:space:]]+[[:space:]]+', '')
where name ~ '^[^[:alnum:][:space:]]+[[:space:]]+[[:alnum:]]';
update public.projects set name = regexp_replace(name, '^[^[:alnum:][:space:]]+[[:space:]]+', '')
where name ~ '^[^[:alnum:][:space:]]+[[:space:]]+[[:alnum:]]';

alter table public.areas enable trigger touch;
alter table public.projects enable trigger touch;

alter table public.areas drop column emoji;

-- +goose Down
set local lock_timeout = '5s';

-- The emoji are gone (data loss): the column comes back empty, and the names
-- stay as they are. The backup has the old names.
alter table public.areas add column emoji text;
alter table public.areas drop constraint areas_icon_check, drop constraint areas_icon_color_check,
  drop column icon, drop column icon_color;
alter table public.projects drop constraint projects_icon_check, drop constraint projects_icon_color_check,
  drop column icon, drop column icon_color;
