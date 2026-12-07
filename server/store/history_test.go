package store

import (
	"context"
	"path/filepath"
	"testing"
)

func openTestDB(t *testing.T) *DB {
	t.Helper()
	db, err := openSQLite(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func insertN(t *testing.T, db *DB, clientID string, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		if _, err := db.Insert(context.Background(), clientID, float64(100+i), nil, nil, "done"); err != nil {
			t.Fatalf("insert: %v", err)
		}
	}
}

func TestListPaginates(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	insertN(t, db, "client-a", 5)
	insertN(t, db, "client-b", 3)

	page1, err := db.List(ctx, "client-a", 2, 0)
	if err != nil || len(page1) != 2 {
		t.Fatalf("page 1: len=%d err=%v, want 2 rows", len(page1), err)
	}
	page2, err := db.List(ctx, "client-a", 2, 2)
	if err != nil || len(page2) != 2 {
		t.Fatalf("page 2: len=%d err=%v, want 2 rows", len(page2), err)
	}
	page3, err := db.List(ctx, "client-a", 2, 4)
	if err != nil || len(page3) != 1 {
		t.Fatalf("page 3: len=%d err=%v, want the last row", len(page3), err)
	}

	seen := map[string]bool{}
	for _, page := range [][]SpeedTest{page1, page2, page3} {
		for _, row := range page {
			if row.ClientID != "client-a" {
				t.Errorf("row belongs to %q, want client-a only", row.ClientID)
			}
			if seen[row.ID] {
				t.Errorf("row %s appeared on two pages", row.ID)
			}
			seen[row.ID] = true
		}
	}
	if len(seen) != 5 {
		t.Errorf("pages covered %d rows, want 5", len(seen))
	}
}

func TestListWithoutPositiveLimitReadsNothing(t *testing.T) {
	db := openTestDB(t)
	insertN(t, db, "client-a", 3)

	for _, limit := range []int{0, -1} {
		rows, err := db.List(context.Background(), "client-a", limit, 0)
		if err != nil || len(rows) != 0 {
			t.Errorf("limit %d: len=%d err=%v, want no rows", limit, len(rows), err)
		}
	}
}

func TestCountForClient(t *testing.T) {
	db := openTestDB(t)
	insertN(t, db, "client-a", 4)
	insertN(t, db, "client-b", 2)

	for client, want := range map[string]int{"client-a": 4, "client-b": 2, "nobody": 0} {
		got, err := db.CountForClient(context.Background(), client)
		if err != nil || got != want {
			t.Errorf("CountForClient(%q) = %d, err=%v, want %d", client, got, err, want)
		}
	}
}

func TestSummarizeUsesOnlyTheNewestWindow(t *testing.T) {
	db := openTestDB(t)
	insertN(t, db, "client-a", scanWindow+5)

	sum, err := db.Summarize(context.Background(), "client-a")
	if err != nil {
		t.Fatalf("summarize: %v", err)
	}
	if len(sum.Scans) != scanWindow {
		t.Errorf("scans = %d, want %d", len(sum.Scans), scanWindow)
	}
	if sum.Latest == nil || sum.Prior == nil {
		t.Error("latest and prior must be set when there are several tests")
	}
}
