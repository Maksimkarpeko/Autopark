ALTER TABLE vehicles ADD COLUMN status TEXT NOT NULL DEFAULT 'active'
    CHECK (status IN ('active','maintenance','retired'));

-- Техобслуживание (в вашей ER: «Техобслуживание»)
CREATE TABLE vehicle_maintenance (
                                     id           INTEGER PRIMARY KEY AUTOINCREMENT,
                                     vehicle_id   INTEGER NOT NULL REFERENCES vehicles(id),
                                     kind         TEXT NOT NULL,          -- «ТО-1», «Замена масла»
                                     performed_at TEXT NOT NULL,          -- 'YYYY-MM-DD'
                                     next_due_at  TEXT,                   -- когда следующее
                                     mileage      INTEGER,
                                     note         TEXT,
                                     employee_id  INTEGER REFERENCES employees(id)   -- кто выполнил
);
CREATE INDEX idx_maintenance_vehicle ON vehicle_maintenance(vehicle_id, performed_at);