CREATE INDEX IF NOT EXISTS idx_listings_item_id_market_hash_name ON listings(item_id, market_hash_name);
CREATE INDEX IF NOT EXISTS idx_listings_user_id ON listings(user_id);
CREATE INDEX IF NOT EXISTS idx_listings_status ON listings(status);
CREATE INDEX IF NOT EXISTS idx_listings_created_at ON listings(created_at);
CREATE INDEX IF NOT EXISTS idx_listings_deleted_at ON listings(deleted_at);