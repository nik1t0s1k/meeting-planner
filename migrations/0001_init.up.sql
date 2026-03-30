CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('admin', 'employee'))
);

CREATE TABLE meetings (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    date_time TIMESTAMP NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('planned', 'completed')),
    created_by INT REFERENCES users(id),
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE topics (
    id SERIAL PRIMARY KEY,
    meeting_id INT REFERENCES meetings(id) ON DELETE CASCADE,
    author_id INT REFERENCES users(id),
    title TEXT NOT NULL,
    description TEXT,
    status TEXT NOT NULL CHECK (status IN ('pending', 'approved', 'rejected')),
    order_no INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW()
);

-- индексы
CREATE INDEX idx_meetings_status_date ON meetings(status, date_time);
CREATE INDEX idx_topics_meeting_status_order ON topics(meeting_id, status, order_no);
CREATE INDEX idx_topics_author_created ON topics(author_id, created_at);