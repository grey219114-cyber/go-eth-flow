-- Migration: 003_indexed_event.sql
-- Description: Create IndexedEvent table for captured blockchain events
-- Created: 2025-12-07

-- IndexedEvent table
CREATE TABLE indexed_event (
    event_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    block_number BIGINT NOT NULL,
    block_timestamp TIMESTAMP NOT NULL,
    transaction_hash VARCHAR(66) NOT NULL,
    log_index INTEGER NOT NULL,
    contract_address VARCHAR(42) NOT NULL,
    event_signature VARCHAR(66) NOT NULL,
    event_name VARCHAR(255) NOT NULL,
    event_parameters JSONB NOT NULL DEFAULT '{}'::jsonb,
    network VARCHAR(50) NOT NULL,
    indexed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    -- Unique constraint: prevent duplicate events (same network, transaction, log index)
    UNIQUE(network, transaction_hash, log_index),

    -- Foreign key to network_config
    CONSTRAINT fk_indexed_event_network
        FOREIGN KEY (network)
        REFERENCES network_config(network_name)
        ON DELETE RESTRICT,

    -- Foreign key to contract_monitor (optional - events might be captured before monitor is configured)
    CONSTRAINT fk_indexed_event_contract_monitor
        FOREIGN KEY (network, contract_address)
        REFERENCES contract_monitor(network, contract_address)
        ON DELETE SET NULL
);

-- Indexes for IndexedEvent (optimized for common query patterns)
CREATE INDEX idx_indexed_event_network_contract_block ON indexed_event(network, contract_address, block_number);
CREATE INDEX idx_indexed_event_network_block ON indexed_event(network, block_number);
CREATE INDEX idx_indexed_event_network_event_signature ON indexed_event(network, event_signature);
CREATE INDEX idx_indexed_event_network_block_timestamp ON indexed_event(network, block_timestamp);
CREATE INDEX idx_indexed_event_transaction_hash ON indexed_event(transaction_hash);
CREATE INDEX idx_indexed_event_created_at ON indexed_event(created_at);
CREATE INDEX idx_indexed_event_event_parameters_gin ON indexed_event USING gin(event_parameters);

-- Check constraints for data validation
ALTER TABLE indexed_event
ADD CONSTRAINT chk_block_number_positive
CHECK (block_number > 0);

ALTER TABLE indexed_event
ADD CONSTRAINT chk_log_index_non_negative
CHECK (log_index >= 0);

ALTER TABLE indexed_event
ADD CONSTRAINT chk_transaction_hash_format
CHECK (transaction_hash ~ '^0x[0-9a-fA-F]{64}$');

ALTER TABLE indexed_event
ADD CONSTRAINT chk_contract_address_format
CHECK (contract_address ~ '^0x[0-9a-fA-F]{40}$');

ALTER TABLE indexed_event
ADD CONSTRAINT chk_event_signature_format
CHECK (event_signature ~ '^0x[0-9a-fA-F]{64}$');

ALTER TABLE indexed_event
ADD CONSTRAINT chk_event_parameters_json
CHECK (jsonb_typeof(event_parameters) = 'object');

-- Create trigger to update created_at (same as indexed_at for new records)
CREATE OR REPLACE FUNCTION set_indexed_event_timestamps()
RETURNS TRIGGER AS $$
BEGIN
    NEW.created_at = NEW.indexed_at;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER set_indexed_event_created_at
    BEFORE INSERT ON indexed_event
    FOR EACH ROW
    EXECUTE FUNCTION set_indexed_event_timestamps();