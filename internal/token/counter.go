// Package token provides token counting utilities using tiktoken encoding.
package token

import (
	"fmt"
	"hash/maphash"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"github.com/pkoukk/tiktoken-go"
)

// Counter handles token counting for text and message arrays.
//
// Conversation clients resend the whole history every turn, so a naive count
// re-tokenizes the entire conversation each request. Measured on the
// production host CPU, a full count of an 845K-token history costs about 1s,
// while a turn only appends a couple of messages. The memo below lets a call
// reuse the token count of the message prefix it shares with a previous call
// and tokenize only the new tail (~0.3ms per turn in the same measurement),
// and it is a cache: results are identical to a full recount.
type Counter struct {
	tiktoken *tiktoken.Tiktoken

	mu   sync.Mutex
	memo []*countMemo
	seed maphash.Seed
	// encodeCalls counts the strings actually handed to the encoder. Tests
	// read it to prove a memoized call tokenizes only the new tail; nothing
	// in production depends on it.
	encodeCalls atomic.Int64
}

// countMemo is one remembered CountMessages call: the message digests in
// order and the running sum of their token contributions (not including the
// start token or the system prompt). prefix[i] is the total for messages[:i],
// so prefix[len(digests)] is the whole message list.
type countMemo struct {
	digests   []uint64
	prefix    []int
	sysDigest uint64
	sysTokens int // contribution of system: CountTokens(system)+5, 0 when empty
}

const (
	// memoEntries bounds how many previous calls are kept for prefix reuse.
	// A handful of interleaved sessions is enough; idle sessions fall out.
	memoEntries = 16
	// memoMessages caps the digests remembered per call. A conversation far
	// larger than any real one is simply counted in full.
	memoMessages = 4096
)

// defaultCacheDir returns a user-writable cache directory for tiktoken files.
// Uses TIKTOKEN_CACHE_DIR or DATA_GYM_CACHE_DIR if already set; otherwise
// defaults to ~/.cache/routatic-proxy/tiktoken to avoid /tmp permission issues.
func defaultCacheDir() string {
	if d := os.Getenv("TIKTOKEN_CACHE_DIR"); d != "" {
		return d
	}
	if d := os.Getenv("DATA_GYM_CACHE_DIR"); d != "" {
		return d
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(os.TempDir(), "data-gym-cache")
	}
	return filepath.Join(home, ".cache", "routatic-proxy", "tiktoken")
}

// NewCounter creates a new token counter with cl100k_base encoding.
func NewCounter() (*Counter, error) {
	// Set process-wide env var before tiktoken loads any encoding files.
	// This is safe because NewCounter is called once at startup.
	_ = os.Setenv("TIKTOKEN_CACHE_DIR", defaultCacheDir())

	enc, err := tiktoken.GetEncoding("cl100k_base")
	if err != nil {
		return nil, fmt.Errorf("failed to get encoding: %w", err)
	}
	return &Counter{tiktoken: enc, seed: maphash.MakeSeed()}, nil
}

// CountTokens counts tokens in a string. tiktoken.Encode cannot fail, so there
// is no error to report.
func (c *Counter) CountTokens(text string) int {
	c.encodeCalls.Add(1)
	return len(c.tiktoken.Encode(text, nil, nil))
}

// MessageContent represents a single message in a conversation.
type MessageContent struct {
	Role        string
	Content     string
	ExtraTokens int
}

// CountMessages counts tokens in a message array.
// Estimates tokens for system prompt + messages with formatting overhead.
//
// The arithmetic is additive: 3 start tokens, then the system prompt plus 5
// when present, then per message its content plus 5 plus its ExtraTokens. A
// conversation resends its whole history each turn, and consecutive calls
// share a long message prefix, so this reuses the token count of the longest
// shared prefix and tokenizes only what is new. The result is identical to
// counting everything from scratch.
//
// Tokenizing is the slow part (tiktoken over megabytes), so it runs outside
// the mutex: two requests never queue behind each other's encoding work.
func (c *Counter) CountMessages(system string, messages []MessageContent) int {
	digests, extra := c.digestsFor(messages)
	sysDigest := maphash.String(c.seed, system)

	c.mu.Lock()
	reuse, reusePrefix := 0, []int(nil)
	if len(digests) <= memoMessages {
		for _, m := range c.memo {
			if n := commonPrefix(m.digests, digests); n > reuse {
				reuse, reusePrefix = n, m.prefix[:n+1]
			}
		}
	}
	sysTokens, sysKnown := 0, system == ""
	if !sysKnown {
		for _, m := range c.memo {
			if m.sysDigest == sysDigest && m.sysTokens > 0 {
				sysTokens, sysKnown = m.sysTokens, true
				break
			}
		}
	}
	c.mu.Unlock()

	// Tokenize only the messages past the shared prefix (and the system
	// prompt, when it is new), outside the lock.
	prefix := make([]int, len(digests)+1)
	copy(prefix, reusePrefix)
	for i := reuse; i < len(digests); i++ {
		prefix[i+1] = prefix[i] + c.CountTokens(messages[i].Content) + 5 + extra[i]
	}
	if !sysKnown {
		sysTokens = c.CountTokens(system) + 5
	}
	total := 3 + prefix[len(digests)]
	if system != "" {
		total += sysTokens
	}

	c.mu.Lock()
	c.remember(&countMemo{digests: digests, prefix: prefix, sysDigest: sysDigest, sysTokens: sysTokens})
	c.mu.Unlock()
	return total
}

// remember stores a call for prefix reuse, replacing an identical call or the
// oldest entry beyond memoEntries. Caller holds c.mu.
func (c *Counter) remember(m *countMemo) {
	if len(m.digests) > memoMessages {
		return
	}
	// Move-to-front: the hottest conversation is looked at first. An entry
	// that duplicates an existing one is replaced in place (its prefix is now
	// this call's), never shared between two entries.
	for i, existing := range c.memo {
		if sameDigests(existing.digests, m.digests) {
			c.memo = append([]*countMemo{m}, append(c.memo[:i:i], c.memo[i+1:]...)...)
			return
		}
	}
	if len(c.memo) >= memoEntries {
		c.memo = c.memo[:memoEntries-1]
	}
	c.memo = append([]*countMemo{m}, c.memo...)
}

// digestsFor returns a per-message digest (content plus extra tokens) and the
// extra tokens slice, computed once per call.
func (c *Counter) digestsFor(messages []MessageContent) ([]uint64, []int) {
	digests := make([]uint64, len(messages))
	extra := make([]int, len(messages))
	for i, msg := range messages {
		digests[i] = messageDigest(c.seed, msg.Content, msg.ExtraTokens)
		extra[i] = msg.ExtraTokens
	}
	return digests, extra
}

// messageDigest hashes a message's content and its extra-token estimate, so
// two messages whose text matches but whose image estimate differs do not
// collide.
func messageDigest(seed maphash.Seed, content string, extra int) uint64 {
	h := maphash.String(seed, content)
	// Mix in the integer without an allocation: splitmix-style fold.
	x := uint64(extra) + 0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	x ^= x >> 31
	return h ^ x
}

func commonPrefix(a, b []uint64) int {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	i := 0
	for i < n && a[i] == b[i] {
		i++
	}
	return i
}

func sameDigests(a, b []uint64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
