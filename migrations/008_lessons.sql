ALTER TABLE theory_lessons ADD COLUMN format TEXT;   -- «Очный лекторий»

-- Норма недельной нагрузки сотрудника, академических часов («Норма: 18 часов в неделю»)
ALTER TABLE employees ADD COLUMN weekly_hours_norm INTEGER NOT NULL DEFAULT 18
    CHECK (weekly_hours_norm BETWEEN 0 AND 60);

-- индексы ускоряют поиск пересечений
CREATE INDEX idx_theory_teacher_date  ON theory_lessons(teacher_id, lesson_date);
CREATE INDEX idx_practice_instructor_date ON practice_lessons(instructor_id, lesson_date);
CREATE INDEX idx_practice_vehicle_date    ON practice_lessons(vehicle_id, lesson_date);