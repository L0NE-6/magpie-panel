package provider

import (
	"testing"
	"time"

	"github.com/yetone/magpie/internal/settings"
)

// a reply names its time in UTC, and the reader set magpie's zone to their own:
// the time of day is the reader's, not the server's (#8236)
func TestBalanceTimeIsReadInTheReadersZone(t *testing.T) {
	sh, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Skip(err)
	}
	zone := func(name string) {
		s := settings.Load()
		s.TimeZone = name
		if err := settings.Save(s); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { zone("") })
	zone("Asia/Shanghai")

	at := time.Now().In(sh).Truncate(time.Minute)
	body := []byte(`{"quota":{"resetsAt":"` + at.UTC().Format(time.RFC3339) + `"}}`)
	got, err := readBalanceTime(body, "quota.resetsAt")
	if err != nil {
		t.Fatal(err)
	}
	if want := at.Format("15:04"); got != want {
		t.Errorf("a UTC %s read as %q, want %q (the reader's zone)", at.UTC().Format(time.RFC3339), got, want)
	}
}
