-- +goose Up
comment on schema lifeos_admin is 'lifeos-admin: goose table, list functions, triggers';

-- +goose Down
comment on schema lifeos_admin is null;
