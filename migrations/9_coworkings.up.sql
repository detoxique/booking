CREATE TABLE coworkings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    address TEXT NOT NULL DEFAULT '',
    plan TEXT NOT NULL DEFAULT 'trial' CHECK (plan IN ('trial', 'starter', 'pro')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO coworkings (id, name, description, address, plan)
VALUES ('00000000-0000-4000-8000-000000000001', 'Demo Coworking',
        'Демонстрационное пространство', 'Москва', 'pro');

ALTER TABLE rooms ADD COLUMN coworking_id UUID NOT NULL
    DEFAULT '00000000-0000-4000-8000-000000000001' REFERENCES coworkings(id);
ALTER TABLE rooms ADD COLUMN price_kopecks INTEGER NOT NULL DEFAULT 100000
    CHECK (price_kopecks > 0);
CREATE INDEX rooms_coworking_idx ON rooms (coworking_id);

CREATE TABLE memberships (
    coworking_id UUID NOT NULL REFERENCES coworkings(id) ON DELETE CASCADE,
    user_id UUID NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('owner', 'admin', 'member')),
    joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (coworking_id, user_id)
);
CREATE INDEX memberships_user_idx ON memberships (user_id);

INSERT INTO memberships (coworking_id, user_id, role) VALUES
('00000000-0000-4000-8000-000000000001', '3d8215c0-973f-47a1-ae8e-f82977a08a2b', 'owner'),
('00000000-0000-4000-8000-000000000001', '6fadfe4a-1cd6-42c8-9069-d7f7596df4db', 'member');

CREATE TABLE invitations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    coworking_id UUID NOT NULL REFERENCES coworkings(id) ON DELETE CASCADE,
    token_hash BYTEA NOT NULL UNIQUE,
    role TEXT NOT NULL CHECK (role IN ('admin', 'member')),
    expires_at TIMESTAMPTZ NOT NULL,
    created_by UUID NOT NULL,
    accepted_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX invitations_coworking_idx ON invitations (coworking_id);

CREATE TABLE subscription_payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    coworking_id UUID NOT NULL REFERENCES coworkings(id) ON DELETE CASCADE,
    user_id UUID NOT NULL,
    plan TEXT NOT NULL CHECK (plan IN ('starter', 'pro')),
    amount_kopecks INTEGER NOT NULL CHECK (amount_kopecks > 0),
    status TEXT NOT NULL CHECK (status IN ('succeeded', 'failed')),
    idempotency_key TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (coworking_id, idempotency_key)
);
