-- 0009: блок «Информация/требования» и тип связи внешней задачи Jira.
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS info TEXT NOT NULL DEFAULT '';
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS extra_info TEXT NOT NULL DEFAULT '';
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS external_link_type TEXT NOT NULL DEFAULT 'relates';
