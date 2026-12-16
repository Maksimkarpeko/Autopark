-- Теоретические занятия (проводятся для группы)
CREATE TABLE theory_lessons (
                                id          INTEGER PRIMARY KEY AUTOINCREMENT,
                                group_id    INTEGER NOT NULL REFERENCES groups(id),
                                teacher_id  INTEGER REFERENCES employees(id),
                                topic       TEXT NOT NULL,
                                description TEXT,
                                lesson_date TEXT NOT NULL,                  -- 'YYYY-MM-DD'
                                start_time  TEXT NOT NULL,                  -- 'HH:MM'
                                end_time    TEXT NOT NULL,
                                hours       INTEGER NOT NULL DEFAULT 2 CHECK (hours > 0),  -- академические часы
                                location    TEXT,                           -- «Учебный класс № 3»
                                address     TEXT,                           -- «Центральный филиал, Ленинградский пр-т, д. 45»
                                status      TEXT NOT NULL DEFAULT 'planned'
                                    CHECK (status IN ('planned','done','cancelled'))
);
CREATE INDEX idx_theory_group_date ON theory_lessons(group_id, lesson_date);

-- Практические занятия (вождение, у каждого ученика свои)
CREATE TABLE practice_lessons (
                                  id            INTEGER PRIMARY KEY AUTOINCREMENT,
                                  student_id    INTEGER NOT NULL REFERENCES students(id),
                                  instructor_id INTEGER REFERENCES employees(id),
                                  vehicle_id    INTEGER REFERENCES vehicles(id),
                                  site_id       INTEGER REFERENCES training_sites(id),
                                  topic         TEXT NOT NULL,
                                  description   TEXT,
                                  lesson_date   TEXT NOT NULL,
                                  start_time    TEXT NOT NULL,
                                  end_time      TEXT NOT NULL,
                                  hours         INTEGER NOT NULL DEFAULT 2 CHECK (hours > 0),
                                  spot          TEXT,                         -- «площадка № 2»
                                  status        TEXT NOT NULL DEFAULT 'planned'
                                      CHECK (status IN ('planned','done','cancelled'))
);
CREATE INDEX idx_practice_student_date ON practice_lessons(student_id, lesson_date);

-- Посещаемость: отметка относится либо к теории, либо к практике
CREATE TABLE attendance (
                            id                 INTEGER PRIMARY KEY AUTOINCREMENT,
                            student_id         INTEGER NOT NULL REFERENCES students(id),
                            theory_lesson_id   INTEGER REFERENCES theory_lessons(id),
                            practice_lesson_id INTEGER REFERENCES practice_lessons(id),
                            status             TEXT NOT NULL
                                CHECK (status IN ('present','absent_excused','absent')),
                            absence_reason     TEXT,
                            comment            TEXT,
                            marked_at          TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
                            CHECK ((theory_lesson_id IS NULL) <> (practice_lesson_id IS NULL)),  -- ровно одно из двух
                            UNIQUE (student_id, theory_lesson_id),
                            UNIQUE (student_id, practice_lesson_id)
);

-- Временные счётчики из шага 3 больше не нужны: часы считаются по занятиям
ALTER TABLE students DROP COLUMN theory_hours_done;
ALTER TABLE students DROP COLUMN driving_hours_done;