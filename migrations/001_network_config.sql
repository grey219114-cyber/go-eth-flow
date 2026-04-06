-- Migration: 001_network_config.sql
-- Description: Create NetworkConfig table for Ethereum network configurations
-- Created: 2025-12-07

-- Enable UUID extension if not already enabled
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- NetworkConfig table
CREATE TABLE network_config (
    network_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    network_name VARCHAR(50) NOT NULL UNIQUE,
    chain_id BIGINT NOT NULL UNIQUE,
    rpc_url TEXT NOT NULL,
    ws_url TEXT,
    block_time_seconds INTEGER NOT NULL DEFAULT 12,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for NetworkConfig
CREATE INDEX idx_network_config_is_active ON network_config(is_active);
CREATE INDEX idx_network_config_created_at ON network_config(created_at);

-- Insert default networks (mainnet and sepolia)
INSERT INTO network_config (network_name, chain_id, rpc_url, ws_url, block_time_seconds, is_active) VALUES
    ('mainnet', 1, 'https://eth-mainnet.g.alchemy.com/v2/your-api-key', 'wss://eth-mainnet.g.alchemy.com/v2/your-api-key', 12, true),
    ('sepolia', 11155111, 'https://eth-sepolia.g.alchemy.com/v2/your-api-key', NULL, 12, true),
    ('goerli', 5, 'https://eth-goerli.g.alchemy.com/v2/your-api-key', NULL, 12, false); -- deprecated but kept for reference

-- Create trigger to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_network_config_updated_at
    BEFORE UPDATE ON network_config
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();