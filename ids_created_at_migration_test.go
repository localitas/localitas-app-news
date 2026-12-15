package news

import (
	"slices"
	"testing"
)

const idsCreatedAtMigration = "20261215-230643-000"

// Articles, read states, subscriptions and article tags stored before the
// migration keep everything they had, each with an ID and made at its own
// time; the search index still finds every article, and forgets a deleted
// one.
func TestIDsCreatedAtMigration_KeepsRowsAndStampsThem(t *testing.T) {
	db := openCoreSQLite(t)
	migrateBetween(t, db, "", idsCreatedAtMigration)
	for _, q := range []string{
		`INSERT INTO feeds (id, url, title, created_at, updated_at) VALUES ('feed-1', 'http://x.test/rss', 'X', 1, 1)`,
		`INSERT INTO articles (id, feed_id, guid, title, description, content, link, author, published_at, fetched_at) VALUES ('art-1', 'feed-1', 'g1', 'Wombats win', 'd', 'the wombat story', 'http://x.test/1', 'Ann', 1600000000, 1700000001)`,
		`INSERT INTO articles (id, feed_id, guid, title, link, published_at, fetched_at) VALUES ('art-2', 'feed-1', 'g2', 'Otters lose', 'http://x.test/2', 1600000001, 1700000002)`,
		`INSERT INTO article_states (user_id, article_id, is_read, is_starred, updated_at) VALUES ('alice', 'art-1', 1, 1, 1700000003)`,
		`INSERT INTO feed_subscriptions (user_id, feed_id, collection_id, created_at) VALUES ('alice', 'feed-1', NULL, 1700000004)`,
		`INSERT INTO user_tags (id, user_id, name, created_at) VALUES ('tag-1', 'alice', 'keep', 1)`,
		`INSERT INTO user_article_tags (article_id, tag_id, created_at) VALUES ('art-1', 'tag-1', 1700000005)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	data := map[string]string{
		"articles":           `SELECT id, feed_id, guid, title, description, content, link, author, image_url, published_at, fetched_at FROM articles ORDER BY id`,
		"article_states":     `SELECT user_id, article_id, is_read, is_starred, updated_at FROM article_states ORDER BY article_id`,
		"feed_subscriptions": `SELECT user_id, feed_id, collection_id, created_at FROM feed_subscriptions ORDER BY feed_id`,
		"user_article_tags":  `SELECT article_id, tag_id, created_at FROM user_article_tags ORDER BY article_id`,
	}
	before := map[string][]string{}
	for table, q := range data {
		before[table] = rowsOf(t, db, q)
	}

	migrateBetween(t, db, idsCreatedAtMigration, "")

	for table, q := range data {
		if after := rowsOf(t, db, q); !slices.Equal(before[table], after) {
			t.Errorf("%s changed: %v, were %v", table, after, before[table])
		}
	}
	requireStamps(t, db, "articles", "id", map[string]int64{"art-1": 1700000001, "art-2": 1700000002})
	requireStamps(t, db, "article_states", "article_id", map[string]int64{"art-1": 1700000003})
	requireStamps(t, db, "(SELECT * FROM feed_subscriptions WHERE user_id = 'alice')", "feed_id", map[string]int64{"feed-1": 1700000004})
	requireStamps(t, db, "user_article_tags", "article_id", map[string]int64{"art-1": 1700000005})

	requireNewRowStamped(t, db, "articles", "id", "art-3", `INSERT INTO articles (id, feed_id, guid, title, content, link, published_at, fetched_at) VALUES ('art-3', 'feed-1', 'g3', 'More wombats', 'wombat', 'http://x.test/3', 1600000002, 1)`)
	requireNewRowStamped(t, db, "article_states", "article_id", "art-2", `INSERT INTO article_states (user_id, article_id, updated_at) VALUES ('alice', 'art-2', 1)`)
	requireNewRowStamped(t, db, "feed_subscriptions", "user_id", "bob", `INSERT INTO feed_subscriptions (user_id, feed_id) VALUES ('bob', 'feed-1')`)
	requireNewRowStamped(t, db, "user_article_tags", "article_id", "art-2", `INSERT INTO user_article_tags (article_id, tag_id) VALUES ('art-2', 'tag-1')`)

	found := func(word string) []string {
		return rowsOf(t, db, `SELECT a.id FROM articles a JOIN articles_fts ON a.rowid = articles_fts.rowid WHERE articles_fts MATCH '`+word+`' ORDER BY a.id`)
	}
	if got := found("wombat"); !slices.Equal(got, []string{"art-1", "art-3"}) {
		t.Fatalf("search for wombat after the migration: %v", got)
	}
	if got := found("otters"); !slices.Equal(got, []string{"art-2"}) {
		t.Fatalf("search for otters after the migration: %v", got)
	}
	if _, err := db.Exec(`DELETE FROM articles WHERE id = 'art-1'`); err != nil {
		t.Fatal(err)
	}
	if got := found("wombat"); !slices.Equal(got, []string{"art-3"}) {
		t.Fatalf("search for wombat after deleting art-1: %v", got)
	}
}
