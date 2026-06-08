-- Smart Parking Management System - Database Schema
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    name VARCHAR(100) NOT NULL,
    phone VARCHAR(20),
    role VARCHAR(20) DEFAULT 'operator' CHECK (role IN ('admin','operator','cashier','viewer')),
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE parking_lots (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    code VARCHAR(20) UNIQUE NOT NULL,
    address TEXT NOT NULL,
    total_spaces INT DEFAULT 0,
    used_spaces INT DEFAULT 0,
    floors INT DEFAULT 1,
    latitude DECIMAL(10,7),
    longitude DECIMAL(10,7),
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active','inactive','maintenance')),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE zones (
    id BIGSERIAL PRIMARY KEY,
    parking_lot_id BIGINT NOT NULL REFERENCES parking_lots(id),
    name VARCHAR(50) NOT NULL,
    floor INT DEFAULT 1,
    type VARCHAR(20) DEFAULT 'standard' CHECK (type IN ('standard','ev','disabled','vip')),
    total_spaces INT DEFAULT 0,
    used_spaces INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE parking_spaces (
    id BIGSERIAL PRIMARY KEY,
    zone_id BIGINT NOT NULL REFERENCES zones(id),
    parking_lot_id BIGINT NOT NULL REFERENCES parking_lots(id),
    code VARCHAR(20) NOT NULL,
    type VARCHAR(20) DEFAULT 'standard',
    status VARCHAR(20) DEFAULT 'available' CHECK (status IN ('available','occupied','reserved','maintenance')),
    sensor_id VARCHAR(50),
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(zone_id, code)
);

CREATE INDEX idx_spaces_status ON parking_spaces(status);
CREATE INDEX idx_spaces_lot ON parking_spaces(parking_lot_id);

CREATE TABLE pricing_rules (
    id BIGSERIAL PRIMARY KEY,
    parking_lot_id BIGINT NOT NULL REFERENCES parking_lots(id),
    zone_type VARCHAR(20) DEFAULT 'standard',
    first_hour_fee DECIMAL(10,2) DEFAULT 5.00,
    hourly_rate DECIMAL(10,2) DEFAULT 3.00,
    max_daily_fee DECIMAL(10,2) DEFAULT 50.00,
    free_minutes INT DEFAULT 15,
    enabled BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE parking_entries (
    id BIGSERIAL PRIMARY KEY,
    parking_lot_id BIGINT NOT NULL REFERENCES parking_lots(id),
    space_id BIGINT REFERENCES parking_spaces(id),
    plate_number VARCHAR(20) NOT NULL,
    entry_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    exit_time TIMESTAMP,
    duration_minutes INT DEFAULT 0,
    fee DECIMAL(10,2) DEFAULT 0,
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active','completed')),
    image_url VARCHAR(500)
);

CREATE INDEX idx_entries_status ON parking_entries(status);
CREATE INDEX idx_entries_plate ON parking_entries(plate_number);

CREATE TABLE payments (
    id BIGSERIAL PRIMARY KEY,
    entry_id BIGINT NOT NULL REFERENCES parking_entries(id),
    plate_number VARCHAR(20) NOT NULL,
    amount DECIMAL(10,2) NOT NULL,
    method VARCHAR(20) NOT NULL CHECK (method IN ('wechat','alipay','cash','card')),
    status VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending','paid','refunded')),
    transaction_no VARCHAR(100),
    paid_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE passes (
    id BIGSERIAL PRIMARY KEY,
    parking_lot_id BIGINT NOT NULL REFERENCES parking_lots(id),
    user_id BIGINT NOT NULL REFERENCES users(id),
    plate_number VARCHAR(20) NOT NULL,
    type VARCHAR(20) NOT NULL CHECK (type IN ('monthly','quarterly','yearly')),
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    amount DECIMAL(10,2) NOT NULL,
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active','expired','cancelled')),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE reservations (
    id BIGSERIAL PRIMARY KEY,
    parking_lot_id BIGINT NOT NULL REFERENCES parking_lots(id),
    space_id BIGINT NOT NULL REFERENCES parking_spaces(id),
    user_id BIGINT NOT NULL REFERENCES users(id),
    plate_number VARCHAR(20) NOT NULL,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    status VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending','active','completed','cancelled')),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE violations (
    id BIGSERIAL PRIMARY KEY,
    parking_lot_id BIGINT NOT NULL REFERENCES parking_lots(id),
    space_id BIGINT REFERENCES parking_spaces(id),
    plate_number VARCHAR(20) NOT NULL,
    type VARCHAR(20) NOT NULL CHECK (type IN ('overtime','unauthorized','blocked','disabled_spot')),
    description TEXT,
    image_url VARCHAR(500),
    fine DECIMAL(10,2) DEFAULT 0,
    status VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending','paid','dismissed')),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE devices (
    id BIGSERIAL PRIMARY KEY,
    parking_lot_id BIGINT NOT NULL REFERENCES parking_lots(id),
    type VARCHAR(20) NOT NULL CHECK (type IN ('barrier','sensor','camera','display')),
    code VARCHAR(50) UNIQUE NOT NULL,
    location VARCHAR(200),
    status VARCHAR(20) DEFAULT 'online' CHECK (status IN ('online','offline','error')),
    last_heartbeat TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO users (username, password, name, phone, role) VALUES
('admin', '$2a$10$dummyhash', 'Admin', '13800000000', 'admin');

INSERT INTO parking_lots (name, code, address, total_spaces, floors) VALUES
('Central Parking', 'CP-001', '123 Main Street', 200, 3);
