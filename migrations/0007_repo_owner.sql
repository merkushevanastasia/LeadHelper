-- 0007_repo_owner.sql — репозитории существуют независимо от проектов:
--  * добавляется колонка владельца (пользователь), чтобы репозиторий,
--    не привязанный ни к одному проекту, не оставался «бесхозным» и был
--    виден своему создателю;
--  * существующие репозитории backfill-ятся из привязанных проектов;
--  * создаётся индекс по владельцу.
-- Миграция идемпотентна и безопасна к повторному прогону.

-- 1. Колонка владельца.
ALTER TABLE repositories ADD COLUMN IF NOT EXISTS owner_id BIGINT REFERENCES users(id);

-- 2. Backfill: владелец = создатель любого связанного проекта (первый по id).
UPDATE repositories r
SET owner_id = (
    SELECT p.owner_id
    FROM project_repositories pr
    JOIN projects p ON p.id = pr.project_id
    WHERE pr.repository_id = r.id
    ORDER BY pr.project_id
    LIMIT 1
)
WHERE r.owner_id IS NULL;

-- 3. Индекс по владельцу.
CREATE INDEX IF NOT EXISTS idx_repositories_owner ON repositories(owner_id);
