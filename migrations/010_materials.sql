-- Материалы и расход материалов (Главная книга)
CREATE TABLE materials (
                           id        INTEGER PRIMARY KEY AUTOINCREMENT,
                           name      TEXT NOT NULL UNIQUE,
                           unit      TEXT NOT NULL DEFAULT 'шт',
                           stock     REAL NOT NULL DEFAULT 0 CHECK (stock >= 0),
                           min_stock REAL NOT NULL DEFAULT 0 CHECK (min_stock >= 0),
                           note      TEXT
);

-- Списание материала: на автомобиль (инструктор) или на нужды мастерской (механик)
CREATE TABLE material_usage (
                                id          INTEGER PRIMARY KEY AUTOINCREMENT,
                                material_id INTEGER NOT NULL REFERENCES materials(id),
                                vehicle_id  INTEGER REFERENCES vehicles(id),
                                employee_id INTEGER REFERENCES employees(id),
                                amount      REAL NOT NULL CHECK (amount > 0),
                                note        TEXT,
                                used_at     TEXT NOT NULL DEFAULT (date('now')),
                                created_at  TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_material_usage_date ON material_usage(used_at);
CREATE INDEX idx_material_usage_material ON material_usage(material_id);
