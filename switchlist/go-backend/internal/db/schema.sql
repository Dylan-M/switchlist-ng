-- Layouts
CREATE TABLE IF NOT EXISTS layouts (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME
);

-- Industries
CREATE TABLE IF NOT EXISTS industries (
    id TEXT PRIMARY KEY,
    layout_id TEXT NOT NULL,
    name TEXT NOT NULL,
    abbr TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    FOREIGN KEY (layout_id) REFERENCES layouts(id),
    UNIQUE(layout_id, abbr)
);

-- Industry Car Types (many-to-many)
CREATE TABLE IF NOT EXISTS industry_car_types (
    id TEXT PRIMARY KEY,
    industry_id TEXT NOT NULL,
    car_type TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (industry_id) REFERENCES industries(id)
);

-- Cars
CREATE TABLE IF NOT EXISTS cars (
    id TEXT PRIMARY KEY,
    layout_id TEXT NOT NULL,
    number TEXT NOT NULL,
    car_type TEXT NOT NULL,
    owner TEXT,
    home TEXT,
    current_location TEXT,
    cargo TEXT,
    note TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    FOREIGN KEY (layout_id) REFERENCES layouts(id),
    UNIQUE(layout_id, number)
);

-- Trains
CREATE TABLE IF NOT EXISTS trains (
    id TEXT PRIMARY KEY,
    layout_id TEXT NOT NULL,
    name TEXT NOT NULL,
    train_type TEXT,
    description TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    FOREIGN KEY (layout_id) REFERENCES layouts(id)
);

-- Train Cars (many-to-many)
CREATE TABLE IF NOT EXISTS train_cars (
    id TEXT PRIMARY KEY,
    train_id TEXT NOT NULL,
    car_id TEXT NOT NULL,
    position INTEGER,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (train_id) REFERENCES trains(id),
    FOREIGN KEY (car_id) REFERENCES cars(id),
    UNIQUE(train_id, car_id)
);

-- Reports
CREATE TABLE IF NOT EXISTS reports (
    id TEXT PRIMARY KEY,
    layout_id TEXT NOT NULL,
    train_id TEXT NOT NULL,
    report_type TEXT NOT NULL,
    content BLOB,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (layout_id) REFERENCES layouts(id),
    FOREIGN KEY (train_id) REFERENCES trains(id)
);

-- Places (stations, towns, yards)
CREATE TABLE IF NOT EXISTS places (
    id TEXT PRIMARY KEY,
    layout_id TEXT NOT NULL,
    name TEXT NOT NULL,
    division TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    FOREIGN KEY (layout_id) REFERENCES layouts(id),
    UNIQUE(layout_id, name)
);

-- Cargos (loads, commodities)
CREATE TABLE IF NOT EXISTS cargos (
    id TEXT PRIMARY KEY,
    layout_id TEXT NOT NULL,
    name TEXT NOT NULL,
    source_id TEXT,
    destination_id TEXT,
    car_type_required TEXT,
    cars_per_month INTEGER,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME,
    FOREIGN KEY (layout_id) REFERENCES layouts(id),
    FOREIGN KEY (source_id) REFERENCES places(id),
    FOREIGN KEY (destination_id) REFERENCES places(id),
    UNIQUE(layout_id, name)
);

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_industries_layout_id ON industries(layout_id);
CREATE INDEX IF NOT EXISTS idx_cars_layout_id ON cars(layout_id);
CREATE INDEX IF NOT EXISTS idx_trains_layout_id ON trains(layout_id);
CREATE INDEX IF NOT EXISTS idx_train_cars_train_id ON train_cars(train_id);
CREATE INDEX IF NOT EXISTS idx_places_layout_id ON places(layout_id);
CREATE INDEX IF NOT EXISTS idx_cargos_layout_id ON cargos(layout_id);
