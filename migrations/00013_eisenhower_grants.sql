-- +goose Up
-- The rights of the other list functions (00004): new functions are
-- executable by public until revoked.
revoke execute on function lifeos_admin.list_quadrant(text), lifeos_admin.list_sort() from public, anon, authenticated;
grant execute on function lifeos_admin.list_quadrant(text), lifeos_admin.list_sort() to lifeos_admin, postgres;

-- +goose Down
revoke execute on function lifeos_admin.list_quadrant(text), lifeos_admin.list_sort() from lifeos_admin, postgres;
grant execute on function lifeos_admin.list_quadrant(text), lifeos_admin.list_sort() to public;
