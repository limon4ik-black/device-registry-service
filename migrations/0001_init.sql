CREATE TABLE processed_files (
    id SERIAL PRIMARY KEY,
    filename TEXT UNIQUE NOT NULL,
    processed_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE device_messages (
    id UUID PRIMARY KEY,
    unit_guid TEXT NOT NULL,
    inventory TEXT,
    msg_id TEXT,
    text TEXT,
    class TEXT,
    level INT,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE parse_errors (
    id UUID PRIMARY KEY,
    filename TEXT,
    line INT,
    error_msg TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_unit_guid ON device_messages(unit_guid);
