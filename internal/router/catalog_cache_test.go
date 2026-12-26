package router

import (
	"context"
	"testing"

	"github.com/routatic/proxy/internal/config"
	"github.com/routatic/proxy/internal/storage"
)

// TestCatalogLoadPanicClearsLoadingState guards the deferred cleanup in
// ModelRouter.catalog: a panic inside the loader used to leave catLoading set
// and its channel unclosed, so every later request blocked on it forever and
// never wrote a response header.
func TestCatalogLoadPanicClearsLoadingState(t *testing.T) {
	// A zero-value Database panics on its first query, standing in for any
	// panic inside the loader.
	r := NewModelRouterWithDB(config.NewAtomicConfig(&config.Config{}, ""), &storage.Database{})
	func() {
		defer func() { _ = recover() }()
		_, _ = r.catalog(context.Background())
	}()

	r.catMu.Lock()
	loading := r.catLoading
	r.catMu.Unlock()
	if loading != nil {
		t.Fatal("catLoading left set after a panicking catalog load; later requests would block forever")
	}
}
