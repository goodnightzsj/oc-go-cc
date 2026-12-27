package token

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/routatic/proxy/internal/testutil/tokenfixture"
)

// The tokenizer fixture is shared with the handlers tests: it loads the real
// cl100k_base vocabulary from an embedded, checksum-verified copy so counting
// tests run offline.
func TestMain(m *testing.M) {
	if err := tokenfixture.Prime(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func TestDefaultCacheDir(t *testing.T) {
	tests := []struct {
		name          string
		tiktokenCache string
		datagymCache  string
		homeDir       string
		want          string
	}{
		{
			name:          "respects TIKTOKEN_CACHE_DIR",
			tiktokenCache: "/custom/path",
			want:          "/custom/path",
		},
		{
			name:         "respects DATA_GYM_CACHE_DIR",
			datagymCache: "/other/path",
			want:         "/other/path",
		},
		{
			name: "falls back to home cache",
			want: filepath.Join(mustHome(), ".cache", "routatic-proxy", "tiktoken"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.tiktokenCache != "" {
				t.Setenv("TIKTOKEN_CACHE_DIR", tt.tiktokenCache)
			} else {
				t.Setenv("TIKTOKEN_CACHE_DIR", "")
			}
			if tt.datagymCache != "" {
				t.Setenv("DATA_GYM_CACHE_DIR", tt.datagymCache)
			} else {
				t.Setenv("DATA_GYM_CACHE_DIR", "")
			}

			got := defaultCacheDir()
			if got != tt.want {
				t.Errorf("defaultCacheDir() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDefaultCacheDir_HomeDirFallback(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows UserHomeDir does not depend only on HOME")
	}
	// When UserHomeDir fails (HOME unset), fall back to temp dir.
	t.Setenv("TIKTOKEN_CACHE_DIR", "")
	t.Setenv("DATA_GYM_CACHE_DIR", "")
	origHome := os.Getenv("HOME")
	t.Setenv("HOME", "")
	t.Cleanup(func() { t.Setenv("HOME", origHome) })

	got := defaultCacheDir()
	want := filepath.Join(os.TempDir(), "data-gym-cache")
	if got != want {
		t.Errorf("defaultCacheDir() = %q, want %q", got, want)
	}
}

func TestDefaultCacheDir_TiktokenTakesPrecedence(t *testing.T) {
	t.Setenv("TIKTOKEN_CACHE_DIR", "/tiktoken/path")
	t.Setenv("DATA_GYM_CACHE_DIR", "/datagym/path")

	got := defaultCacheDir()
	if got != "/tiktoken/path" {
		t.Errorf("defaultCacheDir() = %q, want /tiktoken/path", got)
	}
}

func mustHome() string {
	h, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}
	return h
}

// countFresh is the original from-scratch count, kept as the oracle the
// memoized CountMessages must agree with exactly.
func countFresh(c *Counter, system string, messages []MessageContent) int {
	total := 3
	if system != "" {
		total += c.CountTokens(system) + 5
	}
	for _, msg := range messages {
		total += c.CountTokens(msg.Content) + 5 + msg.ExtraTokens
	}
	return total
}

func message(role, content string) MessageContent {
	return MessageContent{Role: role, Content: content}
}

// A conversation that grows by appending messages (the shape every CLI client
// has) must give the same answer as counting from scratch, while tokenizing
// only the messages it has not seen.
func TestCountMessagesAppendMatchesFreshRecount(t *testing.T) {
	c, err := NewCounter()
	if err != nil {
		t.Fatal(err)
	}
	history := []MessageContent{message("user", "first question about the build")}
	for i := 0; i < 6; i++ {
		got := c.CountMessages("you are helpful", history)
		want := countFresh(c, "you are helpful", history)
		if got != want {
			t.Fatalf("turn %d: memoized count = %d, fresh recount = %d", i, got, want)
		}
		history = append(history, message("assistant", fmt.Sprintf("answer number %d with some words", i)), message("user", fmt.Sprintf("follow-up %d", i)))
	}
}

// Any call that shares no prefix with the previous one (a new session, an
// edited history, a changed system prompt) must still match the full recount,
// and reusing a per-message hit must not leak across different extra-token
// weights.
func TestCountMessagesDivergentCallsMatchFreshRecount(t *testing.T) {
	c, err := NewCounter()
	if err != nil {
		t.Fatal(err)
	}
	base := []MessageContent{message("user", "alpha beta gamma"), message("assistant", "delta epsilon")}
	cases := []struct {
		system   string
		messages []MessageContent
	}{
		{"system one", base},
		{"system one", append(append([]MessageContent{}, base...), message("user", "new tail"))},
		// Same text, different ExtraTokens must not reuse the bare count.
		{"system one", []MessageContent{message("user", "alpha beta gamma"), {Role: "user", Content: "alpha beta gamma", ExtraTokens: 1500}}},
		// Edited history: a different first message.
		{"system one", []MessageContent{message("user", "edited start"), message("assistant", "delta epsilon")}},
		// Changed system prompt, same messages.
		{"a different system prompt", base},
		// Empty system prompt.
		{"", base},
		// Empty message list.
		{"system one", nil},
	}
	for i, tc := range cases {
		got := c.CountMessages(tc.system, tc.messages)
		want := countFresh(c, tc.system, tc.messages)
		if got != want {
			t.Fatalf("case %d: memoized count = %d, fresh recount = %d", i, got, want)
		}
	}
}

// Concurrent callers share one Counter. The memo must stay consistent under
// -race and every answer must still equal the fresh recount.
func TestCountMessagesConcurrentMatchesFreshRecount(t *testing.T) {
	c, err := NewCounter()
	if err != nil {
		t.Fatal(err)
	}
	const workers = 6
	results := make(chan int, workers)
	for w := 0; w < workers; w++ {
		go func(w int) {
			history := []MessageContent{message("user", fmt.Sprintf("session %d starts here", w))}
			for turn := 0; turn < 4; turn++ {
				history = append(history, message("assistant", fmt.Sprintf("ok %d-%d", w, turn)), message("user", fmt.Sprintf("next %d-%d", w, turn)))
				got := c.CountMessages(fmt.Sprintf("system %d", w), history)
				want := countFresh(c, fmt.Sprintf("system %d", w), history)
				if got != want {
					results <- 1
					return
				}
			}
			results <- 0
		}(w)
	}
	for w := 0; w < workers; w++ {
		if <-results != 0 {
			t.Fatal("concurrent memoized count disagreed with fresh recount")
		}
	}
}

// The memo must actually skip the encoder for the shared prefix: appending
// two messages to a long history tokenizes two messages (plus nothing else),
// not the whole history.
func TestCountMessagesTokenizesOnlyTheNewTail(t *testing.T) {
	c, err := NewCounter()
	if err != nil {
		t.Fatal(err)
	}
	history := make([]MessageContent, 0, 60)
	for i := 0; i < 50; i++ {
		history = append(history, message("user", fmt.Sprintf("message %d with some content to tokenize", i)))
	}
	c.CountMessages("system prompt", history)
	before := c.encodeCalls.Load()

	history = append(history, message("assistant", "new answer"), message("user", "new question"))
	got := c.CountMessages("system prompt", history)
	encoded := c.encodeCalls.Load() - before
	// One encode per new message; the system prompt and the 50 shared
	// messages are remembered. Read before the fresh recount below, which
	// encodes everything itself.
	if encoded != 2 {
		t.Fatalf("incremental call encoded %d strings, want 2 (the two new messages)", encoded)
	}
	if want := countFresh(c, "system prompt", history); got != want {
		t.Fatalf("memoized count = %d, fresh recount = %d", got, want)
	}
}
