-- 0005_checklists.sql — пункты чек-листов задач («В рамках текущей задачи»
-- и DOD) хранятся в базе данных и доступны во всех задачах проекта.

CREATE TABLE IF NOT EXISTS checklist_items (
    id         BIGSERIAL PRIMARY KEY,
    project_id BIGINT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    section    TEXT NOT NULL CHECK (section IN ('scope', 'dod')),
    text       TEXT NOT NULL,
    position   INT NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS checklist_items_project_idx ON checklist_items (project_id, section, position);

-- Засевка дефолтных пунктов для проектов без чек-листа (идемпотентно).
INSERT INTO checklist_items (project_id, section, text, position)
SELECT p.id, 'scope', s.text, s.pos
FROM projects p
CROSS JOIN (VALUES
    ('Написать/поправить UT', 0),
    ('Локально проверить работоспособность', 1),
    ('Написать/поправить ИТ', 2)
) AS s(text, pos)
WHERE NOT EXISTS (
    SELECT 1 FROM checklist_items c WHERE c.project_id = p.id AND c.section = 'scope'
);

INSERT INTO checklist_items (project_id, section, text, position)
SELECT p.id, 'dod', s.text, s.pos
FROM projects p
CROSS JOIN (VALUES
    ('Реализация проверена и соответствует постановке', 0),
    ('Дополнен swagger', 1),
    ('UT написаны/поправлены и успешно проходят', 2),
    ('Новые методы задокументированы', 3),
    ('Работоспособность проверена локально', 4),
    ('Добавленный код проходит по codestyle-у и linter-у', 5),
    ('Получено минимум 2 approve-а от команды разработки', 6)
) AS s(text, pos)
WHERE NOT EXISTS (
    SELECT 1 FROM checklist_items c WHERE c.project_id = p.id AND c.section = 'dod'
);
