-- B-10. Итог теста и пробного КТ показывает достижения, полученные этим завершением. Повторный вызов отдаёт
-- сохранённый итог, поэтому они хранятся вместе с ним: [{"id": "tests", "level": 1}, …]. Названия — из каталога в коде.

-- +goose Up
alter table test_attempts add column achievements jsonb not null default '[]' check (jsonb_typeof(achievements) = 'array');
alter table kt_attempts add column achievements jsonb not null default '[]' check (jsonb_typeof(achievements) = 'array');

-- +goose Down
alter table kt_attempts drop column achievements;
alter table test_attempts drop column achievements;
