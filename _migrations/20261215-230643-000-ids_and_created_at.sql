-- Every record has its own internal ID and the moment it was made. Articles
-- keep their IDs and were made when fetched. Read states, subscriptions and
-- article tags stay keyed as they were and gain a ULID beside the key; a
-- read state was made no later than it last changed. SQLite cannot add a
-- column with a non-constant default, so each table is rebuilt
-- (https://sqlite.org/lang_altertable.html#otheralter) with its indexes and
-- triggers. The rebuilt articles take new rowids, so their search index is
-- rebuilt from them.

CREATE TABLE IF NOT EXISTS articles_new (
    id TEXT PRIMARY KEY,
    feed_id TEXT NOT NULL,
    guid TEXT NOT NULL,
    title TEXT NOT NULL,
    description TEXT DEFAULT '',
    content TEXT DEFAULT '',
    link TEXT NOT NULL,
    author TEXT DEFAULT '',
    image_url TEXT DEFAULT '',
    published_at INTEGER NOT NULL,
    fetched_at INTEGER NOT NULL,
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    FOREIGN KEY (feed_id) REFERENCES feeds(id) ON DELETE CASCADE,
    UNIQUE(feed_id, guid)
);

INSERT INTO articles_new (id, feed_id, guid, title, description, content, link, author, image_url, published_at, fetched_at, created_at)
SELECT id, feed_id, guid, title, description, content, link, author, image_url, published_at, fetched_at, fetched_at
FROM articles;

DROP TABLE articles;

ALTER TABLE articles_new RENAME TO articles;

CREATE INDEX IF NOT EXISTS idx_articles_feed ON articles(feed_id);
CREATE INDEX IF NOT EXISTS idx_articles_published ON articles(published_at DESC);

CREATE TRIGGER IF NOT EXISTS articles_ai AFTER INSERT ON articles BEGIN
    INSERT INTO articles_fts(rowid, id, title, description, content, author)
    VALUES (new.rowid, new.id, new.title, new.description, new.content, new.author);
END;

CREATE TRIGGER IF NOT EXISTS articles_ad AFTER DELETE ON articles BEGIN
    INSERT INTO articles_fts(articles_fts, rowid, id, title, description, content, author)
    VALUES ('delete', old.rowid, old.id, old.title, old.description, old.content, old.author);
END;

CREATE TRIGGER IF NOT EXISTS articles_au AFTER UPDATE ON articles BEGIN
    INSERT INTO articles_fts(articles_fts, rowid, id, title, description, content, author)
    VALUES ('delete', old.rowid, old.id, old.title, old.description, old.content, old.author);
    INSERT INTO articles_fts(rowid, id, title, description, content, author)
    VALUES (new.rowid, new.id, new.title, new.description, new.content, new.author);
END;

INSERT INTO articles_fts(articles_fts) VALUES ('rebuild');

CREATE TABLE IF NOT EXISTS article_states_new (
    id TEXT NOT NULL UNIQUE DEFAULT (gen_ulid()),
    user_id TEXT NOT NULL,
    article_id TEXT NOT NULL,
    is_read INTEGER NOT NULL DEFAULT 0,
    is_starred INTEGER NOT NULL DEFAULT 0,
    updated_at INTEGER NOT NULL,
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (user_id, article_id),
    FOREIGN KEY (article_id) REFERENCES articles(id) ON DELETE CASCADE
);

INSERT INTO article_states_new (id, user_id, article_id, is_read, is_starred, updated_at, created_at)
SELECT gen_ulid(), user_id, article_id, is_read, is_starred, updated_at, updated_at
FROM article_states;

DROP TABLE article_states;

ALTER TABLE article_states_new RENAME TO article_states;

CREATE TABLE IF NOT EXISTS feed_subscriptions_new (
    id TEXT NOT NULL UNIQUE DEFAULT (gen_ulid()),
    user_id TEXT NOT NULL,
    feed_id TEXT NOT NULL,
    collection_id TEXT,
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (user_id, feed_id),
    FOREIGN KEY (feed_id) REFERENCES feeds(id) ON DELETE CASCADE,
    FOREIGN KEY (collection_id) REFERENCES collections(id) ON DELETE SET NULL
);

INSERT INTO feed_subscriptions_new (id, user_id, feed_id, collection_id, created_at)
SELECT gen_ulid(), user_id, feed_id, collection_id, created_at
FROM feed_subscriptions;

DROP TABLE feed_subscriptions;

ALTER TABLE feed_subscriptions_new RENAME TO feed_subscriptions;

CREATE INDEX IF NOT EXISTS idx_feed_subscriptions_feed ON feed_subscriptions(feed_id);
CREATE INDEX IF NOT EXISTS idx_feed_subscriptions_collection ON feed_subscriptions(collection_id);

CREATE TABLE IF NOT EXISTS user_article_tags_new (
    id TEXT NOT NULL UNIQUE DEFAULT (gen_ulid()),
    article_id TEXT NOT NULL,
    tag_id TEXT NOT NULL,
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (article_id, tag_id),
    FOREIGN KEY (article_id) REFERENCES articles(id) ON DELETE CASCADE,
    FOREIGN KEY (tag_id) REFERENCES user_tags(id) ON DELETE CASCADE
);

INSERT INTO user_article_tags_new (id, article_id, tag_id, created_at)
SELECT gen_ulid(), article_id, tag_id, created_at
FROM user_article_tags;

DROP TABLE user_article_tags;

ALTER TABLE user_article_tags_new RENAME TO user_article_tags;

CREATE INDEX IF NOT EXISTS idx_user_article_tags_tag ON user_article_tags(tag_id);
