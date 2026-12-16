-- Пересоздаём groups: добавляем статус и форму «weekend» (изменить CHECK иначе нельзя)
CREATE TABLE groups_new (
                            id                  INTEGER PRIMARY KEY AUTOINCREMENT,
                            name                TEXT NOT NULL,
                            branch              TEXT,
                            category            TEXT NOT NULL DEFAULT 'B',
                            study_form          TEXT NOT NULL DEFAULT 'evening'
                                CHECK (study_form IN ('day','evening','weekend')),
                            status              TEXT NOT NULL DEFAULT 'studying'
                                CHECK (status IN ('studying','exam_prep','finished')),
                            start_date          TEXT NOT NULL,
                            planned_end_date    TEXT,
                            theory_hours_total  INTEGER NOT NULL DEFAULT 134,
                            driving_hours_total INTEGER NOT NULL DEFAULT 56,
                            teacher_id          INTEGER REFERENCES employees(id),
                            site_id             INTEGER REFERENCES training_sites(id)
);

INSERT INTO groups_new (id, name, branch, category, study_form, start_date, planned_end_date,
                        theory_hours_total, driving_hours_total, teacher_id, site_id)
SELECT id, name, branch, category, study_form, start_date, planned_end_date,
       theory_hours_total, driving_hours_total, teacher_id, site_id
FROM groups;

DROP TABLE groups;
ALTER TABLE groups_new RENAME TO groups;

CREATE UNIQUE INDEX idx_groups_name ON groups(name);