CREATE TABLE IF NOT EXISTS rooms(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    description VARCHAR(255),
    capacity INT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);