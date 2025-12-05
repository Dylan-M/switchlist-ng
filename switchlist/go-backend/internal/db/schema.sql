-- Layouts
CREATE TABLE IF NOT EXISTS layouts (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Industries
CREATE TABLE IF NOT EXISTS industries (
    id TEXT PRIMARY KEY,
    layout_id TEXT NOT NULL,
    name TEXT NOT NULL,
    abbr TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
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

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_industries_layout_id ON industries(layout_id);
CREATE INDEX IF NOT EXISTS idx_cars_layout_id ON cars(layout_id);
CREATE INDEX IF NOT EXISTS idx_trains_layout_id ON trains(layout_id);
CREATE INDEX IF NOT EXISTS idx_train_cars_train_id ON train_cars(train_id);
