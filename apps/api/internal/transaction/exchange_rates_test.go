package transaction

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestFrankfurterCachesOnlyValidRates(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.RequestURI != "/EUR/RSD" {
			t.Errorf("unexpected request to currency provider: %s %s", r.Method, r.RequestURI)
		}
		switch requests.Add(1) {
		case 1:
			fmt.Fprint(w, `{"base":"EUR","quote":"USD","date":"2026-12-28","rate":117.6486}`)
		case 2:
			fmt.Fprint(w, `{"base":"EUR","quote":"RSD","date":"2026-12-28","rate":0.00}`)
		default:
			fmt.Fprint(w, `{"base":"EUR","quote":"RSD","date":"2026-12-28","rate":117.6486}`)
		}
	}))
	defer server.Close()

	provider := NewFrankfurter()
	provider.baseURL = server.URL
	for _, description := range []string{"mismatched quote", "zero rate"} {
		if _, err := provider.RateToRSD(t.Context(), "EUR"); err == nil {
			t.Fatalf("expected the %s to be rejected", description)
		}
	}
	for range 2 {
		rate, err := provider.RateToRSD(t.Context(), "EUR")
		if err != nil || rate.Value != "117.6486" || rate.Date != "2026-12-28" {
			t.Fatalf("unexpected rate: %+v, %v", rate, err)
		}
	}
	if got := requests.Load(); got != 3 {
		t.Fatalf("got %d requests, want three requests and a cache hit", got)
	}
}
