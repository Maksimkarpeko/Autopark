ALTER TABLE employees ADD COLUMN status TEXT NOT NULL DEFAULT 'active'
    CHECK (status IN ('active','dismissed'));

ALTER TABLE users ADD COLUMN status TEXT NOT NULL DEFAULT 'active'
    CHECK (status IN ('active','blocked'));

-- у сотрудника и у учащегося не больше одной учётной записи
CREATE UNIQUE INDEX idx_users_employee ON users(employee_id) WHERE employee_id IS NOT NULL;
CREATE UNIQUE INDEX idx_users_student  ON users(student_id)  WHERE student_id  IS NOT NULL;

CREATE INDEX idx_employees_position ON employees(position, status);