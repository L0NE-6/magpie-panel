package gateway

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/access"
	"github.com/yetone/magpie/internal/settings"
)

// A gateway key held to some models (#882) is refused a draw by any other,
// whether the caller names the model or magpie picks one: the check ran only
// for a named model, so a caller that named none was answered by whichever
// model magpie's own pick draws with (#8012).
func TestGatewayKeyHoldsADrawThatNamesNoModel(t *testing.T) {
	fresh(t)
	plan := &fake{t: t, ctype: "application/json", reply: `{"data":[{"url":"https://plan.invalid/a.png"}]}`}
	spare := &fake{t: t, ctype: "application/json", reply: `{"data":[{"url":"https://spare.invalid/a.png"}]}`}
	twoProviders(t, plan, spare)
	// magpie's own pick draws with plan's model, while the key holds spare/*
	st := settings.Load()
	st.ImageGen = "plan/m1"
	if err := settings.Save(st); err != nil {
		t.Fatal(err)
	}
	keys, secrets := newCaller(t, "Held")
	if _, err := access.Update("models-key", access.Change{Key: keys[0].ID, Models: []string{"spare/*"}}); err != nil {
		t.Fatal(err)
	}
	h := New().Handler()
	r := httptest.NewRequest("POST", "/v1/images/generations", strings.NewReader(`{"prompt":"a cat"}`))
	r.Header.Set("Authorization", "Bearer "+secrets[0])
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code < 400 {
		t.Fatalf("an unnamed draw answered %d for a key held to spare/*, while magpie's pick draws with plan/m1: %s", w.Code, w.Body.String())
	}
	if plan.calls != 0 || spare.calls != 0 {
		t.Fatalf("an unnamed draw was answered by a provider the key may not use: plan %d spare %d", plan.calls, spare.calls)
	}
}
