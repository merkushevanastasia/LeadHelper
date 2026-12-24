-- 0004_relations.sql — отношения между сущностями:
--  * репозиторий ↔ проект — многие-ко-многим (junction project_repositories);
--  * репозиторий ↔ ветка — один-ко-многим (branches.repository_id).
-- Миграция идемпотентна: шаги, зависящие от прежних колонок, выполняются
-- только при их наличии.

-- 1. Junction-таблица «проект ↔ репозиторий» (many-to-many).
CREATE TABLE IF NOT EXISTS project_repositories (
    project_id    BIGINT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    repository_id BIGINT NOT NULL REFERENCES repositories(id) ON DELETE CASCADE,
    PRIMARY KEY (project_id, repository_id)
);
CREATE INDEX IF NOT EXISTS project_repositories_repository_id_idx ON project_repositories (repository_id);

-- 2. Перенос связей из старой одиночной колонки repositories.project_id.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'repositories' AND column_name = 'project_id'
    ) THEN
        INSERT INTO project_repositories (project_id, repository_id)
        SELECT project_id, id FROM repositories WHERE project_id IS NOT NULL
        ON CONFLICT DO NOTHING;
    END IF;
END $$;

-- 3. Ветки: колонка repository_id (один-ко-многим: один репозиторий — много веток).
ALTER TABLE branches ADD COLUMN IF NOT EXISTS repository_id BIGINT REFERENCES repositories(id) ON DELETE CASCADE;

-- 3a. Перенос из старой many-to-many таблицы repository_branches (первый репозиторий ветки).
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.tables WHERE table_name = 'repository_branches'
    ) THEN
        UPDATE branches b
        SET repository_id = sub.repository_id
        FROM (
            SELECT DISTINCT ON (branch_id) branch_id, repository_id
            FROM repository_branches
            ORDER BY branch_id, repository_id
        ) sub
        WHERE b.id = sub.branch_id AND b.repository_id IS NULL;
    END IF;
END $$;

-- 3b. Перенос из репозиториев проекта (первый репозиторий проекта) —
--     только если у веток ещё есть устаревшая колонка project_id.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'branches' AND column_name = 'project_id'
    ) THEN
        UPDATE branches b
        SET repository_id = sub.repository_id
        FROM (
            SELECT DISTINCT ON (pr.project_id) pr.project_id, pr.repository_id
            FROM project_repositories pr
            ORDER BY pr.project_id, pr.repository_id
        ) sub
        WHERE b.project_id = sub.project_id AND b.repository_id IS NULL;
    END IF;
END $$;

-- 3c. repository_id обязателен (только если нет веток без репозитория).
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM branches WHERE repository_id IS NULL) THEN
        ALTER TABLE branches ALTER COLUMN repository_id SET NOT NULL;
    END IF;
END $$;

-- 4. Удаляем старые структуры: many-to-many ветки и репозиториев и одиночные колонки.
DROP TABLE IF EXISTS repository_branches;
ALTER TABLE branches DROP COLUMN IF EXISTS project_id;
ALTER TABLE repositories DROP COLUMN IF EXISTS project_id;
