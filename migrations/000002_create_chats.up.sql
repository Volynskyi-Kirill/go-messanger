CREATE TABLE IF NOT EXISTS chats (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	type VARCHAR(255) NOT NULL CHECK (type IN ('direct', 'group')),
	name VARCHAR(255),
	creator_id UUID NOT NULL,
    deleted_at TIMESTAMPTZ,
	created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

	CONSTRAINT fk_chat_creator FOREIGN KEY (creator_id) REFERENCES users(id) 
);