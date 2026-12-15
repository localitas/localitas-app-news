package news

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"
)

const idsPerKind = 50

// assertULIDsInCreationOrder fails unless every id is a ULID and the ids,
// listed in the order they were made, are strictly increasing: distinct, and
// sorting them gives creation order.
func assertULIDsInCreationOrder(t *testing.T, kind string, ids []string) {
	t.Helper()
	if len(ids) == 0 {
		t.Fatalf("no %s ids", kind)
	}
	for i, id := range ids {
		if _, err := ulid.ParseStrict(id); err != nil {
			t.Fatalf("%s id %q is not a ULID: %v", kind, id, err)
		}
		if i > 0 && ids[i-1] >= id {
			t.Fatalf("%s ids out of creation order or repeated: %q then %q", kind, ids[i-1], id)
		}
	}
}

// Collections, feeds, articles and tags made back to back get distinct
// ULIDs that sort in the order they were made.
func TestStore_RecordIDsAreULIDsInCreationOrder(t *testing.T) {
	app, _ := newOwnershipApp(t)
	s := app.Store
	ctx := context.Background()

	var collectionIDs, feedIDs, articleIDs, tagIDs []string
	for i := range idsPerKind {
		c, err := s.CreateCollection(ctx, "alice", fmt.Sprintf("Collection %d", i), "", "")
		if err != nil {
			t.Fatal(err)
		}
		collectionIDs = append(collectionIDs, c.ID)
	}
	for i := range idsPerKind {
		f, err := s.AddFeed(ctx, "alice", fmt.Sprintf("https://example.com/feed-%d.xml", i), fmt.Sprintf("Feed %d", i), "")
		if err != nil {
			t.Fatal(err)
		}
		feedIDs = append(feedIDs, f.ID)
	}
	for i := range idsPerKind {
		a := &ParsedArticle{GUID: fmt.Sprintf("guid-%d", i), Title: fmt.Sprintf("Story %d", i), PublishedAt: time.Now().UTC()}
		if added, err := s.InsertArticleIfNew(ctx, feedIDs[0], a); err != nil || !added {
			t.Fatalf("insert article %d: added=%v err=%v", i, added, err)
		}
	}
	rows, err := s.db.QueryContext(ctx, "SELECT id FROM articles ORDER BY rowid")
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		articleIDs = append(articleIDs, id)
	}
	rows.Close()
	if len(articleIDs) != idsPerKind {
		t.Fatalf("stored %d articles, want %d", len(articleIDs), idsPerKind)
	}
	for i := range idsPerKind {
		tag, err := s.CreateTag(ctx, "alice", fmt.Sprintf("tag-%d", i), "")
		if err != nil {
			t.Fatal(err)
		}
		tagIDs = append(tagIDs, tag.ID)
	}

	assertULIDsInCreationOrder(t, "collection", collectionIDs)
	assertULIDsInCreationOrder(t, "feed", feedIDs)
	assertULIDsInCreationOrder(t, "article", articleIDs)
	assertULIDsInCreationOrder(t, "tag", tagIDs)
}

// A second user subscribing to a feed someone already follows shares its
// first ULID rather than getting a new one.
func TestAddFeed_SharedFeedKeepsItsFirstULID(t *testing.T) {
	app, _ := newOwnershipApp(t)
	ctx := context.Background()
	alice, err := app.Store.AddFeed(ctx, "alice", "https://example.com/shared.xml", "Shared", "")
	if err != nil {
		t.Fatal(err)
	}
	bob, err := app.Store.AddFeed(ctx, "bob", "https://example.com/shared.xml", "Shared", "")
	if err != nil {
		t.Fatal(err)
	}
	if bob.ID != alice.ID {
		t.Fatalf("one feed got two ids: %s and %s", alice.ID, bob.ID)
	}
	assertULIDsInCreationOrder(t, "feed", []string{alice.ID})
}

// The Favorites tag a user is given on first listing has a ULID.
func TestListTags_FavoritesTagHasAULID(t *testing.T) {
	app, _ := newOwnershipApp(t)
	tags, err := app.Store.ListTags(context.Background(), "alice")
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 1 || tags[0].Name != favoritesTag {
		t.Fatalf("tags %+v, want just %s", tags, favoritesTag)
	}
	assertULIDsInCreationOrder(t, "tag", []string{tags[0].ID})
}
