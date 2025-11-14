DELETE FROM user_roles
WHERE
    name IN ('admin', 'organizer', 'user', 'kassa');

DROP TRIGGER update_organizations_updated_at ON organizations;

DROP TRIGGER update_users_updated_at ON users;

DROP TRIGGER reset_verification_trigger ON users;

DROP TRIGGER delete_expired_otps_trigger ON otps;

DROP FUNCTION update_updated_at_column ();

DROP FUNCTION reset_verification_on_contact_change ();

DROP FUNCTION delete_expired_otps ();

DROP VIEW valid_otps;

DROP TABLE organization_users;

DROP TABLE organizations;

DROP TABLE otps;

DROP TABLE users CASCADE;

DROP TABLE user_roles CASCADE;

DROP EXTENSION "uuid-ossp";

DROP EXTENSION "pgcrypto";