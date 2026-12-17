package app

import (
	"context"
	"errors"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/andy-takker/telegram_channel_watcher_go/internal/domain"
	"github.com/andy-takker/telegram_channel_watcher_go/internal/infra/state"
)

type fakeScraper struct {
	posts []domain.Post
}

func (f *fakeScraper) Fetch(context.Context, domain.ChannelUsername) ([]domain.Post, error) {
	return f.posts, nil
}

// fakeNotifier records delivered messages and fails the call with index failAt (0-based)
// across its lifetime. failAt < 0 disables failures.
type fakeNotifier struct {
	sent   []string
	calls  int
	failAt int
}

func (f *fakeNotifier) Send(_ context.Context, text string) error {
	defer func() { f.calls++ }()
	if f.calls == f.failAt {
		return errors.New("send failed")
	}
	f.sent = append(f.sent, text)
	return nil
}

func posts(ids ...int) []domain.Post {
	out := make([]domain.Post, 0, len(ids))
	for _, id := range ids {
		out = append(out, domain.Post{ID: id, URL: "https://t.me/ch/" + strconv.Itoa(id), Text: "post " + strconv.Itoa(id)})
	}
	return out
}

func sentIDs(t *testing.T, msgs []string) []string {
	t.Helper()
	ids := make([]string, 0, len(msgs))
	for _, m := range msgs {
		head, _, _ := strings.Cut(m, ":")
		ids = append(ids, head)
	}
	return ids
}

func assertSent(t *testing.T, n *fakeNotifier, want ...string) {
	t.Helper()
	got := sentIDs(t, n.sent)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("sent = %v, want %v", got, want)
	}
}

func TestTickForwardsOnlyMatchingPosts(t *testing.T) {
	sc := &fakeScraper{posts: []domain.Post{
		{ID: 1, URL: "u1", Text: "Bitcoin is up"},
		{ID: 2, URL: "u2", Text: "weather report"},
		{ID: 3, URL: "u3", Text: "more BITCOIN news"},
	}}
	n := &fakeNotifier{failAt: -1}
	st := state.NewMemory()
	a := &App{Scraper: sc, Notifier: n, State: st, Keyword: "bitcoin"}

	if err := a.Tick(context.Background()); err != nil {
		t.Fatalf("Tick: %v", err)
	}
	assertSent(t, n, "#1", "#3")
	if got := st.Get(); got != 3 {
		t.Fatalf("last seen = %d, want 3", got)
	}
}

func TestTickSkipsAlreadySeenPosts(t *testing.T) {
	sc := &fakeScraper{posts: posts(1, 2, 3)}
	n := &fakeNotifier{failAt: -1}
	st := state.NewMemory()
	st.Set(2)
	a := &App{Scraper: sc, Notifier: n, State: st, Keyword: "post"}

	if err := a.Tick(context.Background()); err != nil {
		t.Fatalf("Tick: %v", err)
	}
	assertSent(t, n, "#3")
}

func TestTickResumesFromFileStateAfterRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "last_seen.json")
	sc := &fakeScraper{posts: posts(10, 11)}

	st, err := state.NewFileStore(path)
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}
	first := &fakeNotifier{failAt: -1}
	a := &App{Scraper: sc, Notifier: first, State: st, Keyword: "post"}
	if err := a.Tick(context.Background()); err != nil {
		t.Fatalf("first Tick: %v", err)
	}
	assertSent(t, first, "#10", "#11")

	// Simulate a restart: a new process opens the same state file.
	sc.posts = posts(10, 11, 12)
	restored, err := state.NewFileStore(path)
	if err != nil {
		t.Fatalf("NewFileStore after restart: %v", err)
	}
	second := &fakeNotifier{failAt: -1}
	a = &App{Scraper: sc, Notifier: second, State: restored, Keyword: "post"}
	if err := a.Tick(context.Background()); err != nil {
		t.Fatalf("second Tick: %v", err)
	}
	assertSent(t, second, "#12")
}

// A failed send in the middle of a batch leaves the checkpoint untouched,
// so the next tick re-sends posts that were already delivered (at-least-once).
func TestTickSendFailureMidBatchRetriesWholeBatch(t *testing.T) {
	sc := &fakeScraper{posts: posts(1, 2, 3)}
	n := &fakeNotifier{failAt: 1}
	st := state.NewMemory()
	a := &App{Scraper: sc, Notifier: n, State: st, Keyword: "post"}

	if err := a.Tick(context.Background()); err == nil {
		t.Fatal("Tick: expected error from failed send")
	}
	assertSent(t, n, "#1")
	if got := st.Get(); got != 0 {
		t.Fatalf("last seen after failure = %d, want 0", got)
	}

	if err := a.Tick(context.Background()); err != nil {
		t.Fatalf("retry Tick: %v", err)
	}
	assertSent(t, n, "#1", "#1", "#2", "#3")
	if got := st.Get(); got != 3 {
		t.Fatalf("last seen after retry = %d, want 3", got)
	}
}

func TestTickReturnsErrorWhenChannelIsEmpty(t *testing.T) {
	a := &App{Scraper: &fakeScraper{}, Notifier: &fakeNotifier{failAt: -1}, State: state.NewMemory(), Keyword: "x"}
	if err := a.Tick(context.Background()); err == nil {
		t.Fatal("Tick: expected error for empty channel")
	}
}
