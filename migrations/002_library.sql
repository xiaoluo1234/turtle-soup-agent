CREATE TABLE IF NOT EXISTS soup_library (
 id smallint PRIMARY KEY CHECK (id=1),
 version bigint NOT NULL,
 items jsonb NOT NULL
);
