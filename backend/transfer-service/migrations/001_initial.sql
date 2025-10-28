-- Create transfers table
CREATE TABLE IF NOT EXISTS transfers (
    id VARCHAR(50) PRIMARY KEY,
    pallet_id VARCHAR(50) NOT NULL,
    from_location VARCHAR(100) NOT NULL,
    to_location VARCHAR(100) NOT NULL,
    status VARCHAR(20) NOT NULL CHECK (status IN ('REQUESTED', 'ACCEPTED', 'COMPLETED', 'REJECTED')),
    requested_by VARCHAR(100) NOT NULL,
    approved_by VARCHAR(100),
    completed_by VARCHAR(100),
    requested_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    approved_at TIMESTAMP,
    completed_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create idempotency table
CREATE TABLE IF NOT EXISTS idempotency_records (
    idempotency_key VARCHAR(100) PRIMARY KEY,
    transfer_id VARCHAR(50) NOT NULL,
    request_status VARCHAR(20) NOT NULL DEFAULT 'PROCESSING',
    response_body TEXT,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (transfer_id) REFERENCES transfers(id)
);

-- Create outbox table for event publishing
CREATE TABLE IF NOT EXISTS transfer_outbox (
    id VARCHAR(50) PRIMARY KEY,
    event_type VARCHAR(50) NOT NULL,
    event_version VARCHAR(10) NOT NULL DEFAULT '1.0',
    correlation_id VARCHAR(50) NOT NULL,
    payload TEXT NOT NULL,
    metadata TEXT,
    published BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    published_at TIMESTAMP
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_transfers_status ON transfers(status);
CREATE INDEX IF NOT EXISTS idx_transfers_pallet_id ON transfers(pallet_id);
CREATE INDEX IF NOT EXISTS idx_transfers_requested_at ON transfers(requested_at);
CREATE INDEX IF NOT EXISTS idx_idempotency_expires_at ON idempotency_records(expires_at);
CREATE INDEX IF NOT EXISTS idx_outbox_published ON transfer_outbox(published);
CREATE INDEX IF NOT EXISTS idx_outbox_created_at ON transfer_outbox(created_at);