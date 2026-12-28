package transaction

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"api/internal/logging"
)

const nbsRateURL = "https://api.frankfurter.dev/v2/providers/nbs/rate"

var rateFormat = regexp.MustCompile(`^[0-9]{1,9}(\.[0-9]{1,12})?$`)

type ExchangeRate struct {
	Value string
	Date  string
}

type cachedRate struct {
	rate      ExchangeRate
	expiresAt time.Time
}

type Frankfurter struct {
	baseURL string
	client  *http.Client
	mu      sync.Mutex
	cache   map[string]cachedRate
}

func NewFrankfurter() *Frankfurter {
	return &Frankfurter{
		baseURL: nbsRateURL,
		client:  &http.Client{Timeout: 2 * time.Second},
		cache:   make(map[string]cachedRate),
	}
}

func (f *Frankfurter) RateToRSD(ctx context.Context, currency string) (_ ExchangeRate, resultErr error) {
	defer logging.Track(ctx, "transaction.exchange_rates", "rate_to_rsd", nil)(&resultErr)

	if currency != "EUR" && currency != "USD" {
		return ExchangeRate{}, errors.New("unsupported conversion currency")
	}

	f.mu.Lock()
	cached := f.cache[currency]
	f.mu.Unlock()
	if time.Now().Before(cached.expiresAt) {
		return cached.rate, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.baseURL+"/"+currency+"/RSD", nil)
	if err != nil {
		return ExchangeRate{}, err
	}
	res, err := f.client.Do(req)
	if err != nil {
		return ExchangeRate{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return ExchangeRate{}, fmt.Errorf("rate provider returned HTTP %d", res.StatusCode)
	}

	var payload struct {
		Base  string      `json:"base"`
		Quote string      `json:"quote"`
		Date  string      `json:"date"`
		Rate  json.Number `json:"rate"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&payload); err != nil {
		return ExchangeRate{}, err
	}
	value := payload.Rate.String()
	if payload.Base != currency || payload.Quote != "RSD" || !validDate(payload.Date) ||
		!rateFormat.MatchString(value) || strings.Trim(value, "0.") == "" {
		return ExchangeRate{}, errors.New("invalid exchange rate response")
	}

	rate := ExchangeRate{Value: value, Date: payload.Date}
	f.mu.Lock()
	f.cache[currency] = cachedRate{rate: rate, expiresAt: time.Now().Add(30 * time.Minute)}
	f.mu.Unlock()
	return rate, nil
}
