-- Сотрудники: преподаватели, инструкторы, админы и т.д.
CREATE TABLE employees (
                           id               INTEGER PRIMARY KEY AUTOINCREMENT,
                           last_name        TEXT NOT NULL,
                           first_name       TEXT NOT NULL,
                           middle_name      TEXT,
                           position         TEXT NOT NULL
                               CHECK (position IN ('teacher','instructor','admin','hr','mechanic')),
                           phone            TEXT,
                           experience_years INTEGER,          -- «Стаж 12 лет»
                           classroom        TEXT              -- «Каб. 204» (для преподавателя теории)
);

-- Учебные площадки (автодромы)
CREATE TABLE training_sites (
                                id      INTEGER PRIMARY KEY AUTOINCREMENT,
                                name    TEXT NOT NULL,             -- «Автодром «Северный»»
                                address TEXT
);

-- Автомобили (закреплены за инструктором)
CREATE TABLE vehicles (
                          id           INTEGER PRIMARY KEY AUTOINCREMENT,
                          employee_id  INTEGER REFERENCES employees(id),
                          brand        TEXT NOT NULL,
                          model        TEXT NOT NULL,
                          plate        TEXT NOT NULL UNIQUE,
                          year         INTEGER,
                          transmission TEXT NOT NULL DEFAULT 'manual'
                              CHECK (transmission IN ('manual','auto')),
                          category     TEXT NOT NULL DEFAULT 'B',
                          note         TEXT                  -- «доп. педали сертифицированы»
);

-- Учебные группы
CREATE TABLE groups (
                        id                   INTEGER PRIMARY KEY AUTOINCREMENT,
                        name                 TEXT NOT NULL,              -- «24-В»
                        branch               TEXT,                       -- «Сокол»
                        category             TEXT NOT NULL DEFAULT 'B',
                        study_form           TEXT NOT NULL DEFAULT 'evening'
                            CHECK (study_form IN ('day','evening')),
                        start_date           TEXT NOT NULL,              -- 'YYYY-MM-DD'
                        planned_end_date     TEXT,
                        theory_hours_total   INTEGER NOT NULL DEFAULT 134,
                        driving_hours_total  INTEGER NOT NULL DEFAULT 56,
                        teacher_id           INTEGER REFERENCES employees(id),
                        site_id              INTEGER REFERENCES training_sites(id)
);

-- Учащиеся
CREATE TABLE students (
                          id            INTEGER PRIMARY KEY AUTOINCREMENT,
                          group_id      INTEGER REFERENCES groups(id),
                          instructor_id INTEGER REFERENCES employees(id),
                          vehicle_id    INTEGER REFERENCES vehicles(id),
                          last_name     TEXT NOT NULL,
                          first_name    TEXT NOT NULL,
                          middle_name   TEXT,
                          birth_date    TEXT,
                          phone         TEXT,
                          email         TEXT,
                          address       TEXT,
                          status        TEXT NOT NULL DEFAULT 'new'
                              CHECK (status IN ('new','studying','graduated','expelled')),
                          registered_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_students_group ON students(group_id);

-- Пользователи (учётные записи для входа)
CREATE TABLE users (
                       id            INTEGER PRIMARY KEY AUTOINCREMENT,
                       email         TEXT NOT NULL UNIQUE COLLATE NOCASE,
                       password_hash TEXT NOT NULL,
                       role          TEXT NOT NULL
                           CHECK (role IN ('student','teacher','instructor','admin','hr','mechanic')),
                       student_id    INTEGER REFERENCES students(id),
                       employee_id   INTEGER REFERENCES employees(id),
                       created_at    TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Договоры обучения
CREATE TABLE contracts (
                           id                   INTEGER PRIMARY KEY AUTOINCREMENT,
                           student_id           INTEGER NOT NULL REFERENCES students(id),
                           number               TEXT NOT NULL UNIQUE,       -- «АШ-842/24»
                           signed_at            TEXT NOT NULL,
                           price                REAL NOT NULL DEFAULT 0,
                           status               TEXT NOT NULL DEFAULT 'active',
                           note                 TEXT,
                           archive_number       TEXT,                       -- «Пакет документов № 842»
                           pdn_consent_received INTEGER NOT NULL DEFAULT 0  -- 0/1
);
CREATE INDEX idx_contracts_student ON contracts(student_id);

-- Документы учащихся (паспорт, мед. справка)
CREATE TABLE student_documents (
                                   id          INTEGER PRIMARY KEY AUTOINCREMENT,
                                   student_id  INTEGER NOT NULL REFERENCES students(id) ON DELETE CASCADE,
                                   doc_type    TEXT NOT NULL CHECK (doc_type IN ('passport','medical','other')),
                                   number      TEXT NOT NULL,
                                   issued_at   TEXT,
                                   issued_by   TEXT,
                                   valid_until TEXT                                 -- срок действия (для мед. справки)
);
CREATE INDEX idx_documents_student ON student_documents(student_id);