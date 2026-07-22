CREATE TABLE IF NOT EXISTS restaurants (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    default_strategy TEXT NOT NULL DEFAULT 'simple_queue',
    created_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS chefs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    restaurant_id INTEGER NOT NULL,
    name TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'available'
);

CREATE TABLE IF NOT EXISTS equipment (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    restaurant_id INTEGER NOT NULL,
    type TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'available'
);

CREATE TABLE IF NOT EXISTS dishes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    restaurant_id INTEGER NOT NULL,
    name TEXT NOT NULL,
    base_prep_seconds INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS dish_equipment (
    dish_id INTEGER NOT NULL,
    equipment_type TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS orders (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    restaurant_id INTEGER NOT NULL,
    status TEXT NOT NULL DEFAULT 'received',
    placed_at DATETIME NOT NULL,
    estimated_completion_at DATETIME NOT NULL,
    assigned_chef_id INTEGER,
    updated_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS order_items (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    order_id INTEGER NOT NULL,
    dish_id INTEGER NOT NULL,
    quantity INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS execution_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    order_id INTEGER NOT NULL,
    restaurant_id INTEGER NOT NULL,
    calculated_at DATETIME NOT NULL,
    estimated_seconds INTEGER NOT NULL,
    elapsed_seconds_at_calc INTEGER NOT NULL,
    order_status TEXT NOT NULL,
    algorithm_used TEXT NOT NULL,
    queue_position INTEGER NOT NULL,
    assigned_chef_id INTEGER,
    metadata TEXT
);
