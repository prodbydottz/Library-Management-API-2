-- Promote an existing registered user to ADMIN.
-- Usage:
--   psql "$DATABASE_URL" -f migrations/002_create_admin.sql -v admin_email="'admin@example.com'"
UPDATE users
SET role = 'ADMIN'
WHERE email = :'admin_email';
