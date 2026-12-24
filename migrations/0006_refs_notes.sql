-- 0006_refs_notes.sql:
--  * у ссылок задачи появляется поле «Название» — текст ссылки;
--  * заметки могут принадлежать и проекту, и репозиторию.

-- 1. Название ссылки (текст, отображаемый в описании задачи).
ALTER TABLE task_refs ADD COLUMN IF NOT EXISTS name TEXT NOT NULL DEFAULT '';

-- Перенос названия из типа ссылки для старых данных.
UPDATE task_refs SET name = label WHERE name = '' AND label <> '';

-- 2. Заметки репозиториев: заметка принадлежит проекту ИЛИ репозиторию.
ALTER TABLE notes ADD COLUMN IF NOT EXISTS repository_id BIGINT REFERENCES repositories(id) ON DELETE CASCADE;
ALTER TABLE notes ALTER COLUMN project_id DROP NOT NULL;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'notes_owner_check'
    ) THEN
        ALTER TABLE notes ADD CONSTRAINT notes_owner_check
            CHECK (project_id IS NOT NULL OR repository_id IS NOT NULL);
    END IF;
END $$;
