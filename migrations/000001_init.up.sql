CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

DO $$ 
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'chat_type') THEN
        CREATE TYPE chat_type AS ENUM('direct', 'group');
    END IF;
END $$;

CREATE TABLE IF NOT EXISTS chats (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	type chat_type NOT NULL,
	name VARCHAR(255),
	creator_id UUID NOT NULL,
	created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

	CONSTRAINT fk_chat_creator FOREIGN KEY (creator_id) REFERENCES users(id) -- TODO:ON DELETE ? CASCADE OR SET_NULL? 
)

-- TODO index for userID? gen_random_uuid? constraint on delete cascade for chat id
CREATE TABLE IF NOT EXISTS chat_participant (
	chat_id UUID ,
	user_id UUID,
	role VARCHAR(255) NOT NULL CHECK (role IN ('admin', 'member')), -- TODO: is it ok? or should use enum?
	joined_at TIMESTAMPTZ DEFAULT NOW(),
	PRIMARY KEY (chat_id, user_id)
)





