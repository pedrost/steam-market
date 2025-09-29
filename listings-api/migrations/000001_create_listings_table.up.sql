CREATE TABLE listings (
    id VARCHAR(36) PRIMARY KEY,
    item_id INTEGER NOT NULL,
    market_hash_name VARCHAR(255) NOT NULL,
    user_id VARCHAR(36) NOT NULL,
    price DECIMAL(10,2) NOT NULL CHECK (price > 0),
    currency VARCHAR(3) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'sold', 'cancelled')),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);