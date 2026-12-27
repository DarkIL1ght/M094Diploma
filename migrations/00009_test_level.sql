-- B-09. Итог теста показывает уровень после него и был ли он новым; повторный вызов отдаёт сохранённое, поэтому XP
-- пользователя до и после завершения хранится вместе с итогом (уровень считает формула в коде).
-- До B-09 XP не начислялся, поэтому у прежних тестов оба значения — 0.

-- +goose Up
alter table test_attempts
    add column xp_before bigint not null default 0 check (xp_before >= 0),
    add column xp_after  bigint not null default 0,
    add constraint test_attempts_xp_after_check check (xp_after >= xp_before);

-- +goose Down
alter table test_attempts
    drop column xp_after,
    drop column xp_before;
