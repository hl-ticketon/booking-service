CREATE EXTENSION "uuid-ossp";

CREATE EXTENSION "pgcrypto";

CREATE TYPE seat_state AS ENUM ('AVAILABLE', 'RESERVED', 'SOLD', 'BLOCKED');
CREATE TYPE event_session_state AS ENUM ('PRE_SELLING', 'SELLING', 'PAUSED', 'SOLD_OUT', 'CANCELED');

CREATE TABLE event_session_states(
    event_session_id UUID PRIMARY KEY,
    state event_session_state NOT NULL
);

CREATE TABLE
    event_session_seats (
        id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
        event_session_id UUID NOT NULL,
        seat_id UUID NOT NULL,
        state seat_state NOT NULL DEFAULT 'AVAILABLE',
        owner_id UUID,
        name TEXT,
        price_in_tiyn BIGINT NOT NULL,
        image_links TEXT[],
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW (),
        updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW (),
        UNIQUE (event_session_id, seat_id)
    );

CREATE TABLE reservations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    event_session_id UUID NOT NULL,
    owner_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW ()
);

CREATE TABLE reservation_seats (
    reservation_id UUID NOT NULL REFERENCES reservations(id) ON DELETE CASCADE,
    event_session_seat_id UUID NOT NULL,
    PRIMARY KEY (reservation_id, event_session_seat_id)
);

CREATE TABLE reservation_payments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    reservation_id UUID UNIQUE NOT NULL REFERENCES reservations(id) ON DELETE CASCADE,
    stripe_session_id TEXT NOT NULL,
    amount_in_tiyn BIGINT NOT NULL,
    currency TEXT NOT NULL,
    status TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW ()
);

CREATE TABLE tickets (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    event_session_id UUID NOT NULL,
    owner_id UUID NOT NULL,
    price_in_tiyn BIGINT NOT NULL,
    stripe_session_id TEXT NOT NULL,
    purchased_at TIMESTAMPTZ NOT NULL DEFAULT NOW (),
    checked_in_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW ()
);

CREATE TABLE ticket_seats (
    ticket_id UUID NOT NULL,
    event_session_seat_id UUID NOT NULL,
    PRIMARY KEY (ticket_id, event_session_seat_id),
    FOREIGN KEY (event_session_seat_id) REFERENCES event_session_seats(id) ON DELETE CASCADE
);


CREATE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER update_event_seats_updated_at
    BEFORE UPDATE ON event_session_seats
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();