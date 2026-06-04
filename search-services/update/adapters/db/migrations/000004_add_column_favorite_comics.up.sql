CREATE TABLE user_favorites (
    user_name VARCHAR(255) REFERENCES users(name) ON DELETE CASCADE,
    comic_id INTEGER REFERENCES comics(id) ON DELETE CASCADE,
    liked_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    PRIMARY KEY (user_name, comic_id)
);

CREATE INDEX idx_user_favorites_user ON user_favorites(user_name);