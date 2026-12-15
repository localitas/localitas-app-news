INSERT OR IGNORE INTO tags (id, name, color, created_at)
VALUES (gen_ulid(), 'Favorites', '#f59e0b', strftime('%s','now'));
