-- 0002_entities.sql — доработки сущностей:
--  * у репозитория появляется ссылка на сам репозиторий (URL);
--  * у задач появляются дата окончания и чек-лист фикс-пунктов.
-- Миграция идемпотентна и безопасна к повторному прогону.
-- Перенос устаревших структур (repositories.project_id, branches.project_id,
-- junction repository_branches) выполняется в 0004_relations.sql.

-- 1. Ссылка на репозиторий (URL).
ALTER TABLE repositories ADD COLUMN IF NOT EXISTS link TEXT NOT NULL DEFAULT '';

-- 2. Задачи: дата окончания и чек-лист фикс-пунктов.
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS end_date DATE;
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS checklist TEXT NOT NULL DEFAULT '';
