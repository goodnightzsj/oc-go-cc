package storage

import (
	"context"
	"testing"
)

// TestCatalogRepoLoadDoesNotPanicWhenModelsQueryFails guards the deferred
// rows.Close closure that used to capture rows by reference: the second query
// reassigned rows, so a failed load left it nil and the deferred Close panicked
// with a nil pointer dereference instead of returning the error.
func TestCatalogRepoLoadDoesNotPanicWhenModelsQueryFails(t *testing.T) {
	db := newCostTestDB(t)
	if _, err := db.DB().Exec(`DROP TABLE models`); err != nil {
		t.Fatalf("drop models table: %v", err)
	}

	if _, err := NewCatalogRepo(db).Load(context.Background()); err == nil {
		t.Fatal("Load returned nil error with the models table missing")
	}
}
