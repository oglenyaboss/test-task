-- Таблица салонов
CREATE TABLE IF NOT EXISTS salons (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    address VARCHAR(500),
    city VARCHAR(100),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Таблица мастеров
CREATE TABLE IF NOT EXISTS masters (
    id SERIAL PRIMARY KEY,
    full_name VARCHAR(255) NOT NULL,
    specialization VARCHAR(100),
    salon_id INTEGER REFERENCES salons(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Таблица пользователей (для curator, manager, owners)
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    avatar_url VARCHAR(500),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Таблица клиентов (компаний)
CREATE TABLE IF NOT EXISTS clients (
    id SERIAL PRIMARY KEY,
    city VARCHAR(100),
    full_address VARCHAR(500),
    short_address VARCHAR(255),
    chairs_count INTEGER,
    curator_id INTEGER REFERENCES users(id),
    manager_id INTEGER REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Таблица владельцев клиентов (many-to-many)
CREATE TABLE IF NOT EXISTS client_owners (
    client_id INTEGER REFERENCES clients(id),
    user_id INTEGER REFERENCES users(id),
    PRIMARY KEY (client_id, user_id)
);

-- Таблица событий
CREATE TABLE IF NOT EXISTS events (
    id SERIAL PRIMARY KEY,
    client_id INTEGER REFERENCES clients(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_by_id INTEGER REFERENCES users(id),
    title VARCHAR(255),
    comment TEXT,
    changes VARCHAR(500)
);

-- Таблица сотрудников клиента
CREATE TABLE IF NOT EXISTS employees (
    id SERIAL PRIMARY KEY,
    client_id INTEGER REFERENCES clients(id),
    name VARCHAR(255),
    avatar_url VARCHAR(500),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Таблица заказов (orders)
CREATE TABLE IF NOT EXISTS orders (
    id SERIAL PRIMARY KEY,
    client_id INTEGER REFERENCES clients(id),
    status VARCHAR(50),
    total_amount DECIMAL(10, 2),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Таблица визитов (visits)
CREATE TABLE IF NOT EXISTS visits (
    id SERIAL PRIMARY KEY,
    client_id INTEGER REFERENCES clients(id),
    master_id INTEGER REFERENCES masters(id),
    visit_date TIMESTAMP,
    status VARCHAR(50),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Индексы для оптимизации поиска
CREATE INDEX IF NOT EXISTS idx_salons_name ON salons(LOWER(name));
CREATE INDEX IF NOT EXISTS idx_salons_address ON salons(LOWER(address));
CREATE INDEX IF NOT EXISTS idx_salons_city ON salons(LOWER(city));
CREATE INDEX IF NOT EXISTS idx_masters_full_name ON masters(LOWER(full_name));
CREATE INDEX IF NOT EXISTS idx_masters_specialization ON masters(LOWER(specialization));
