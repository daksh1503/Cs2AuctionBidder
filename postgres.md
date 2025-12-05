You can check the account was created:

docker exec -it auction-postgres psql -U auction_user -d auction_db

-- List all tables
\dt

-- Check the users table structure
\d users

-- See if any users exist (should be empty for now)
SELECT * FROM users;

-- Exit psql
\q