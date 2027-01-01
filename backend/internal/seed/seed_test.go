package seed

import (
	"context"
	"testing"

	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/media"
	"mathsmp/backend/internal/storage"
	"mathsmp/backend/internal/testutil"
)

func TestRunIdempotent(t *testing.T) {
	pool := testutil.NewTestDB(t)
	testutil.TruncateAll(t, pool)
	images := media.NewHandler(sqlcdb.New(pool), storage.NewMemory(), 0)
	for range 2 {
		if err := Run(context.Background(), pool, images); err != nil {
			t.Fatal(err)
		}
		var babs, subs, publishedSubs int
		if err := pool.QueryRow(context.Background(), `SELECT (SELECT count(*) FROM chapters), count(*), count(*) FILTER (WHERE is_published) FROM subchapters`).Scan(&babs, &subs, &publishedSubs); err != nil || babs != 5 || subs != 7 || publishedSubs != 6 {
			t.Fatalf("bab=%d subbab=%d terbit=%d err=%v", babs, subs, publishedSubs, err)
		}
		var total, published, media, bad int
		err := pool.QueryRow(context.Background(), `SELECT count(*), count(*) FILTER (WHERE is_published),
			(SELECT count(*) FROM media_assets),
			count(*) FILTER (WHERE is_published AND (explanation_md = '' OR
				(SELECT count(*) FROM question_options o WHERE o.question_id = q.id AND o.is_correct) <> 1))
			FROM questions q`).Scan(&total, &published, &media, &bad)
		if err != nil || total != 42 || published != 36 || media != 1 || bad != 0 {
			t.Fatalf("total=%d terbit=%d media=%d rusak=%d err=%v", total, published, media, bad, err)
		}
	}
}
