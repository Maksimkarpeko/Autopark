-- Флаг «допуск к аттестации подтверждён учебной частью» (ставит сотрудник)
ALTER TABLE students ADD COLUMN admission_confirmed INTEGER NOT NULL DEFAULT 0
    CHECK (admission_confirmed IN (0, 1));

-- Экзамены (проводятся для группы)
CREATE TABLE exams (
                       id               INTEGER PRIMARY KEY AUTOINCREMENT,
                       group_id         INTEGER NOT NULL REFERENCES groups(id),
                       kind             TEXT NOT NULL
                           CHECK (kind IN ('internal_theory','internal_practical','gai')),
                       title            TEXT NOT NULL,     -- «Внутренний теоретический экзамен (допуск к ГАИ)»
                       short_title      TEXT NOT NULL,     -- «Внутренний экзамен: Теория ПДД» (строка таблицы)
                       summary          TEXT,              -- подпись под названием в таблице
                       description      TEXT,              -- описание в зелёной карточке
                       stage            TEXT,              -- «Этап I: квалификационный контроль»
                       session          TEXT,              -- «05-24»
                       exam_date        TEXT NOT NULL,     -- 'YYYY-MM-DD'
                       start_time       TEXT NOT NULL,     -- 'HH:MM'
                       location         TEXT,              -- «Класс № 1, Центр»
                       location_note    TEXT,              -- «Центральный филиал»
                       questions_count  INTEGER,           -- 20 вопросов
                       max_errors       INTEGER,           -- не более 1 ошибки
                       arrival_minutes  INTEGER NOT NULL DEFAULT 15,
                       commission_chair TEXT,              -- председатель комиссии
                       notice           TEXT,              -- «При себе иметь паспорт...»
                       status           TEXT NOT NULL DEFAULT 'planned'
                           CHECK (status IN ('planned','done','cancelled'))
);
CREATE INDEX idx_exams_group_date ON exams(group_id, exam_date);

-- Результаты экзаменов: у одного ученика по одному экзамену может быть несколько попыток
CREATE TABLE exam_results (
                              id          INTEGER PRIMARY KEY AUTOINCREMENT,
                              exam_id     INTEGER NOT NULL REFERENCES exams(id),
                              student_id  INTEGER NOT NULL REFERENCES students(id),
                              attempt_no  INTEGER NOT NULL DEFAULT 1 CHECK (attempt_no >= 1),
                              outcome     TEXT NOT NULL CHECK (outcome IN ('passed','failed')),
                              score       TEXT,                   -- «19 из 20»
                              comment     TEXT,
                              recorded_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
                              UNIQUE (exam_id, student_id, attempt_no)
);

-- Результаты обучения: зачёты и контрольные тесты
CREATE TABLE training_results (
                                  id                 INTEGER PRIMARY KEY AUTOINCREMENT,
                                  student_id         INTEGER NOT NULL REFERENCES students(id),
                                  kind               TEXT NOT NULL CHECK (kind IN ('theory','practice')),
                                  theory_lesson_id   INTEGER REFERENCES theory_lessons(id),
                                  practice_lesson_id INTEGER REFERENCES practice_lessons(id),
                                  result_date        TEXT NOT NULL,
                                  title              TEXT NOT NULL,
                                  subtitle           TEXT,
                                  outcome            TEXT NOT NULL DEFAULT 'pending'
                                      CHECK (outcome IN ('passed','failed','pending')),
                                  grade              TEXT,            -- «20 из 20», «0 штрафных баллов»
                                  comment            TEXT,            -- «верных ответов (100% точность)»
                                  recorded_at        TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
                                  CHECK (theory_lesson_id IS NULL OR practice_lesson_id IS NULL)
);
CREATE INDEX idx_training_results_student ON training_results(student_id, result_date);