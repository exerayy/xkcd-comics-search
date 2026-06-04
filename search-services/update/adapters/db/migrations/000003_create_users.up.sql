CREATE TABLE users (
    name VARCHAR(255) PRIMARY KEY,
    hashed_password TEXT NOT NULL,
    role user_role NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);