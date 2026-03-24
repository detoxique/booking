CREATE TABLE IF NOT EXISTS bookings(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slot_id UUID NOT NULL UNIQUE REFERENCES slots(id) ON DELETE CASCADE,
    user_id UUID NOT NULL,
    status VARCHAR(9) CHECK (status IN('active', 'cancelled')),
    created_at TIMESTAMPTZ DEFAULT NOW()
);