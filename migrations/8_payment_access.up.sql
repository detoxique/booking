ALTER TABLE bookings DROP CONSTRAINT IF EXISTS bookings_slot_id_key;
ALTER TABLE bookings DROP CONSTRAINT IF EXISTS bookings_status_check;
ALTER TABLE bookings ALTER COLUMN status TYPE VARCHAR(20);
ALTER TABLE bookings ADD CONSTRAINT bookings_status_check
  CHECK (status IN ('pending_payment', 'active', 'cancelled', 'expired'));
ALTER TABLE bookings ADD COLUMN payment_expires_at TIMESTAMPTZ;
CREATE UNIQUE INDEX bookings_occupied_slot_idx ON bookings (slot_id)
  WHERE status IN ('pending_payment', 'active');

ALTER TABLE rooms ADD COLUMN restricted BOOLEAN NOT NULL DEFAULT FALSE;
CREATE TABLE room_access (
  room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
  user_id UUID NOT NULL,
  PRIMARY KEY (room_id, user_id)
);

CREATE TABLE payments (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  booking_id UUID NOT NULL UNIQUE REFERENCES bookings(id) ON DELETE CASCADE,
  user_id UUID NOT NULL,
  idempotency_key TEXT NOT NULL,
  amount_kopecks INTEGER NOT NULL CHECK (amount_kopecks > 0),
  status TEXT NOT NULL CHECK (status IN ('pending', 'succeeded', 'failed')),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (user_id, idempotency_key)
);

CREATE TABLE booking_qr (
  booking_id UUID PRIMARY KEY REFERENCES bookings(id) ON DELETE CASCADE,
  token_hash BYTEA NOT NULL UNIQUE,
  issued_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
