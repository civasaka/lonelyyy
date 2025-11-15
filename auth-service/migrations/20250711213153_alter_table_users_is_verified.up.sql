ALTER TABLE users ADD COLUMN is_verified BOOLEAN DEFAULT false;

CREATE TABLE email_verification_tokens (
                                           token TEXT PRIMARY KEY,
                                           user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
                                           created_at TIMESTAMP DEFAULT NOW()
);

