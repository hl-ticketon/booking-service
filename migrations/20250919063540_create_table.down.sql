DROP TRIGGER update_event_seats_updated_at ON event_session_seats;

DROP FUNCTION update_updated_at_column ();

DROP TABLE ticket_seats;

DROP TABLE tickets;

DROP TABLE reservation_payments;

DROP TABLE reservation_seats;

DROP TABLE reservations;

DROP TABLE event_session_seats;

DROP TABLE event_session_states;

DROP TYPE event_session_state;

DROP TYPE seat_state;

DROP EXTENSION "pgcrypto";

DROP EXTENSION "uuid-ossp";