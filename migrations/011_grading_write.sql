-- Кто поставил отметку/результат: связь с сотрудником (для журнала и ответственности).
ALTER TABLE attendance ADD COLUMN marked_by INTEGER REFERENCES employees(id);
ALTER TABLE training_results ADD COLUMN recorded_by INTEGER REFERENCES employees(id);
ALTER TABLE exam_results ADD COLUMN recorded_by INTEGER REFERENCES employees(id);

CREATE INDEX idx_attendance_theory   ON attendance(theory_lesson_id);
CREATE INDEX idx_attendance_practice ON attendance(practice_lesson_id);
CREATE INDEX idx_exam_results_exam   ON exam_results(exam_id);
CREATE INDEX idx_training_results_kind ON training_results(kind, result_date);
