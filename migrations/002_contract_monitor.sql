-- Migration: 002_contract_monitor.sql
-- Description: Create ContractMonitor table for configured smart contract monitoring
-- Created: 2025-12-07

-- ContractMonitor table
CREATE TABLE contract_monitor (
    monitor_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    contract_address VARCHAR(42) NOT NULL,
    network VARCHAR(50) NOT NULL,
    contract_name VARCHAR(255),
    abi_hash VARCHAR(64) NOT NULL,
    abi_json TEXT NOT NULL,
    events_to_monitor JSONB DEFAULT '[]'::jsonb,
    start_block BIGINT,
    last_processed_block BIGINT,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    -- Unique constraint: one monitor per contract per network
    UNIQUE(network, contract_address),

    -- Foreign key to network_config
    CONSTRAINT fk_contract_monitor_network
        FOREIGN KEY (network)
        REFERENCES network_config(network_name)
        ON DELETE RESTRICT
);

-- Indexes for ContractMonitor
CREATE INDEX idx_contract_monitor_network_contract ON contract_monitor(network, contract_address);
CREATE INDEX idx_contract_monitor_is_active ON contract_monitor(is_active);
CREATE INDEX idx_contract_monitor_network_active ON contract_monitor(network, is_active);
CREATE INDEX idx_contract_monitor_last_processed_block ON contract_monitor(last_processed_block) WHERE last_processed_block IS NOT NULL;
CREATE INDEX idx_contract_monitor_created_at ON contract_monitor(created_at);

-- Check constraint for valid Ethereum address format
ALTER TABLE contract_monitor
ADD CONSTRAINT chk_contract_address_format
CHECK (contract_address ~ '^0x[0-9a-fA-F]{40}$');

-- Check constraint for valid network reference (enforced by foreign key)
-- Check constraint for valid JSON in events_to_monitor
ALTER TABLE contract_monitor
ADD CONSTRAINT chk_events_to_monitor_json
CHECK (jsonb_typeof(events_to_monitor) = 'array');

-- Check constraint for valid JSON in abi_json
ALTER TABLE contract_monitor
ADD CONSTRAINT chk_abi_json
CHECK (abi_json IS NOT NULL AND abi_json != '');

-- Create trigger to update updated_at timestamp
CREATE TRIGGER update_contract_monitor_updated_at
    BEFORE UPDATE ON contract_monitor
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();