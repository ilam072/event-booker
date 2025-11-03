CREATE TABLE IF NOT EXISTS events
(
    id BIGSERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    event_time TIMESTAMP WITH TIME ZONE NOT NULL,
    capacity INT NOT NULL CHECK (capacity >= 0),
    reserved_count INT NOT NULL DEFAULT 0, -- confirmed + pending
    booking_ttl BIGINT NOT NULL DEFAULT 3600,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS users
(
    id UUID PRIMARY KEY,
    email TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TYPE booking_status AS ENUM ('pending','confirmed','cancelled');

CREATE TABLE IF NOT EXISTS bookings
(
    id BIGSERIAL PRIMARY KEY,
    event_id BIGINT REFERENCES events(id) ON DELETE CASCADE,
    user_id UUID NULL, -- или email/phone
    status booking_status NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    expires_at TIMESTAMP WITH TIME ZONE NULL -- optional convenience
);

CREATE INDEX idx_bookings_status_expires ON bookings (status, expires_at);
