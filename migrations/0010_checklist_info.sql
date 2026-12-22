-- 0010_checklist_info.sql — раздел «Информация/требования (ОБЯЗАТЕЛЬНО К
-- ОЗНАКОМЛЕНИЮ)» в чек-листах проектов: выбранные пункты блока описания
-- задачи хранятся наряду с «Действиями» и DOD.

ALTER TABLE checklist_items DROP CONSTRAINT IF EXISTS checklist_items_section_check;
ALTER TABLE checklist_items ADD CONSTRAINT checklist_items_section_check
    CHECK (section IN ('scope', 'dod', 'info'));

-- Засевка дефолтного пункта «Основная постановка...» для проектов без
--(info)-чек-листа (идемпотентно).
INSERT INTO checklist_items (project_id, section, text, position)
SELECT p.id, 'info', s.text, s.pos
FROM projects p
CROSS JOIN (VALUES
    ('Основная постановка находится в корневой задаче', 0)
) AS s(text, pos)
WHERE NOT EXISTS (
    SELECT 1 FROM checklist_items c WHERE c.project_id = p.id AND c.section = 'info'
);
