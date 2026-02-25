-- Drop users table
DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS chat_participants;
DROP TABLE IF EXISTS chats;
DROP TABLE IF EXISTS users;

DROP TYPE IF EXISTS chat_type;

DROP INDEX IF EXISTS idx_chat_participant_user_id;
DROP INDEX IF EXISTS idx_messages_chat_created;