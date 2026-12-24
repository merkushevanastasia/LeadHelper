-- 0008_jira_keys.sql — привязка к Jira:
--  * projects.jira_project_key — ключ Jira-проекта, в который экспортируются
--    декомпозиции проекта (пусто — используется глобальный JIRA_PROJECT_KEY
--    из конфигурации);
--  * tasks.external_jira_key — номер внешней задачи Jira; при экспорте для
--    неё создаётся связь Relates (кросс-проектно).
-- Миграция идемпотентна и безопасна к повторному прогону.

ALTER TABLE projects ADD COLUMN IF NOT EXISTS jira_project_key TEXT NOT NULL DEFAULT '';
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS external_jira_key TEXT NOT NULL DEFAULT '';
