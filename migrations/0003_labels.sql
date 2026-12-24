-- 0003_labels.sql — метки проектов, связи задач с метками и репозиториями
-- (многие-ко-многим), поле «место доработок» задачи.
-- Все изменения идемпотентны, повторный прогон безопасен.

CREATE TABLE IF NOT EXISTS labels (
    id          BIGSERIAL PRIMARY KEY,
    project_id  BIGINT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT labels_project_name_unique UNIQUE (project_id, name)
);

CREATE TABLE IF NOT EXISTS task_labels (
    task_id  BIGINT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    label_id BIGINT NOT NULL REFERENCES labels(id) ON DELETE CASCADE,
    PRIMARY KEY (task_id, label_id)
);

CREATE TABLE IF NOT EXISTS task_repos (
    task_id       BIGINT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    repository_id BIGINT NOT NULL REFERENCES repositories(id) ON DELETE CASCADE,
    PRIMARY KEY (task_id, repository_id)
);

ALTER TABLE tasks ADD COLUMN IF NOT EXISTS work_area TEXT NOT NULL DEFAULT '';

-- Перенос связей задачи с репозиторием из старой одиночной колонки —
-- только если колонка существует; затем удаляем старые одиночные колонки.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'tasks' AND column_name = 'repository_id'
    ) THEN
        INSERT INTO task_repos (task_id, repository_id)
        SELECT id, repository_id FROM tasks WHERE repository_id IS NOT NULL
        ON CONFLICT DO NOTHING;

        ALTER TABLE tasks DROP COLUMN repository_id;
    END IF;
END $$;

ALTER TABLE tasks DROP COLUMN IF EXISTS label_id;

CREATE INDEX IF NOT EXISTS task_labels_label_id_idx ON task_labels (label_id);
CREATE INDEX IF NOT EXISTS task_repos_repository_id_idx ON task_repos (repository_id);
