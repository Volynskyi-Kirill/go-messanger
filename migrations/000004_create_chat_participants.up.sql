CREATE TABLE IF NOT EXISTS chat_participants (
	chat_id UUID,
	user_id UUID,
	role VARCHAR(255) NOT NULL DEFAULT 'member' CHECK (role IN ('admin', 'member')) ,
	joined_at TIMESTAMPTZ DEFAULT NOW(),
	PRIMARY KEY (chat_id, user_id),

	CONSTRAINT fk_chat FOREIGN KEY (chat_id) REFERENCES chats(id) ON DELETE CASCADE,
	CONSTRAINT fk_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_chat_participant_user_id ON chat_participants(user_id);