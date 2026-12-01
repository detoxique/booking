ALTER TABLE bookings ADD COLUMN price_kopecks INTEGER;
UPDATE bookings b SET price_kopecks = r.price_kopecks
FROM slots s JOIN rooms r ON r.id = s.room_id
WHERE b.slot_id = s.id;
ALTER TABLE bookings ALTER COLUMN price_kopecks SET NOT NULL;
ALTER TABLE bookings ADD CONSTRAINT bookings_price_positive CHECK (price_kopecks > 0);
