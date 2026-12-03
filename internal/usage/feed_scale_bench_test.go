package usage

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/sessions"
)

// #8752: feedRefresh reads every call the period holds on each refresh, so a
// ledger of millions costs its whole size in the heap each poll. This measures
// that cost as the ledger grows, with the memo cleared as the next poll does.
func BenchmarkFeedRefreshByLedgerSize(b *testing.B) {
	for _, n := range []int{10_000, 50_000, 200_000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			h := b.TempDir()
			for _, k := range []string{"HOME", "USERPROFILE", "XDG_CONFIG_HOME"} {
				old, had := os.LookupEnv(k)
				b.Cleanup(func() {
					if had {
						os.Setenv(k, old)
					} else {
						os.Unsetenv(k)
					}
				})
			}
			os.Setenv("HOME", h)
			os.Setenv("USERPROFILE", h)
			os.Setenv("XDG_CONFIG_HOME", h+"/.config")
			ResetFeedForTest()
			b.Cleanup(ResetFeedForTest)
			feedLoad() // the entries the refresh compares against

			base := time.Now().Add(-24 * time.Hour)
			calls := make([]sessions.Call, n)
			for i := range calls {
				calls[i] = sessions.Call{
					Time:    base.Add(time.Duration(i) * time.Second),
					Agent:   "codex",
					Session: fmt.Sprintf("s-%d", i/10),
					Model:   "gpt-6",
					Tokens:  sessions.Tokens{Input: 100, Output: 20},
				}
			}
			old := LogCalls
			b.Cleanup(func() { LogCalls = old })
			LogCalls = func(time.Time) []sessions.Call { return calls }

			// the first refresh fills the feed; the ones measured are the polls
			// after it, which is what the report's steady spikes are
			if _, err := feedRefresh(0, ""); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				feed.Lock()
				feed.memo = nil
				feed.Unlock()
				if _, err := feedRefresh(0, ""); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
