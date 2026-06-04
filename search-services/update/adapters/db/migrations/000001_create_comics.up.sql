CREATE TABLE comics (
    id INTEGER PRIMARY KEY,
    url TEXT,
    image_url TEXT,
    words TEXT[],
    date DATE,
    downloaded_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    status_ok BOOLEAN DEFAULT TRUE NOT NULL
);