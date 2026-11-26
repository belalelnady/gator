-- +goose Up
CREATE TABLE posts(
  id UUID PRIMARY KEY,
  created_at  TIMESTAMP NOT NULL,
  updated_at  TIMESTAMP NOT NULL,
  published_at  TIMESTAMP ,
  title TEXT ,
  description TEXT ,
  url  TEXT UNIQUE NOT NULL,
  feed_id  UUID  NOT NULL,
  CONSTRAINT fk_user 
        FOREIGN KEY (feed_id) 
        REFERENCES feeds(id) 
        ON DELETE CASCADE
);
-- +goose Down
DROP TABLE posts;