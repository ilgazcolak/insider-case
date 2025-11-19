CREATE TABLE IF NOT EXISTS events (
    id              BIGSERIAL PRIMARY KEY,
    event_name      VARCHAR(100) NOT NULL,
    channel         VARCHAR(50) NOT NULL,
    campaign_id     VARCHAR(100),
    user_id         VARCHAR(100) NOT NULL,
    timestamp       INT,
    tags            TEXT[],
    metadata        JSONB
);

ALTER TABLE events ADD CONSTRAINT uniq_event_user_time UNIQUE (event_name, user_id, timestamp);

CREATE INDEX idx_events_eventname_timestamp_userid ON events (event_name, timestamp, user_id);

CREATE INDEX idx_events_event_name ON events(event_name);

CREATE INDEX idx_events_timestamp ON events(timestamp);
