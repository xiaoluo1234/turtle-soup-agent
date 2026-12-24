CREATE TABLE IF NOT EXISTS soup_games(gid text PRIMARY KEY, state jsonb NOT NULL);
 CREATE TABLE IF NOT EXISTS soup_messages(gid text, mid text, reply text NOT NULL, PRIMARY KEY(gid,mid));
