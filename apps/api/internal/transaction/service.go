package transaction

import (
	"api/internal/logging"
	"context"
	"errors"
	"log/slog"
	"math"
	"math/big"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	errNotFound              = errors.New("transaction not found")
	errInvalidBalanceDate    = errors.New("balance date must be a valid YYYY-MM-DD date")
	errSourceUnavailable     = errors.New("the selected person is no longer available as a source")
	errDebtPersonUnavailable = errors.New("the selected person is no longer available for debt")
	valueFormat              = regexp.MustCompile(`^(0|[1-9][0-9]{0,14})(\.[0-9]{1,4})?$`)
)

type IRepository interface {
	Balances(ctx context.Context, userID int64, asOf string) (CurrencyBalances, error)
	Search(ctx context.Context, userID int64, params SearchParams) ([]Transaction, error)
	Categories(ctx context.Context, userID int64) ([]string, error)
	Sources(ctx context.Context, userID int64) ([]Source, error)
	Add(ctx context.Context, userID int64, data CreateTransaction) (int64, error)
	Delete(ctx context.Context, userID, id int64) error
}

type exchangeRates interface {
	RateToRSD(ctx context.Context, currency string) (ExchangeRate, error)
}

type Service struct {
	repo  IRepository
	rates exchangeRates
}

func NewService(repo IRepository, rates exchangeRates) *Service {
	return &Service{repo: repo, rates: rates}
}

func (s *Service) Balance(ctx context.Context, userID int64, asOf string) (_ Balance, resultErr error) {
	defer logging.Track(ctx, "transaction.service", "balance", balanceFailure)(&resultErr)
	if !validDate(asOf) {
		return Balance{}, errInvalidBalanceDate
	}

	balances, err := s.repo.Balances(ctx, userID, asOf)
	if err != nil {
		return Balance{}, err
	}
	response := Balance{Currencies: balances}

	total, ok := new(big.Rat).SetString(balances.RSD)
	if !ok {
		return Balance{}, errors.New("invalid RSD balance")
	}
	for _, foreign := range []struct{ currency, value string }{
		{"EUR", balances.EUR},
		{"USD", balances.USD},
	} {
		amount, ok := new(big.Rat).SetString(foreign.value)
		if !ok {
			return Balance{}, errors.New("invalid foreign currency balance")
		}
		if amount.Sign() == 0 {
			continue
		}

		rate, err := s.rates.RateToRSD(ctx, foreign.currency)
		if err != nil {
			if ctx.Err() != nil {
				return Balance{}, ctx.Err()
			}
			return Balance{Currencies: balances}, nil
		}
		value, ok := new(big.Rat).SetString(rate.Value)
		if !ok || value.Sign() <= 0 {
			return Balance{Currencies: balances}, nil
		}

		total.Add(total, amount.Mul(amount, value))
		response.Rates = append(response.Rates, AppliedRate{Currency: foreign.currency, Date: rate.Date})
	}

	displayTotal := total.FloatString(2)
	if displayTotal == "-0.00" {
		displayTotal = "0.00"
	}
	response.TotalRSD = &displayTotal
	return response, nil
}

func balanceFailure(err error) (slog.Level, string) {
	if errors.Is(err, errInvalidBalanceDate) {
		return logging.InvalidInput(err)
	}
	return logging.Failure(err)
}

func (s *Service) Search(ctx context.Context, userID int64, params SearchParams) (_ []Transaction, resultErr error) {
	defer logging.Track(ctx, "transaction.service", "search", nil)(&resultErr)
	return s.repo.Search(ctx, userID, params)
}

func (s *Service) Categories(ctx context.Context, userID int64) (_ []string, resultErr error) {
	defer logging.Track(ctx, "transaction.service", "categories", nil)(&resultErr)
	return s.repo.Categories(ctx, userID)
}

func (s *Service) Sources(ctx context.Context, userID int64) (_ []Source, resultErr error) {
	defer logging.Track(ctx, "transaction.service", "sources", nil)(&resultErr)
	return s.repo.Sources(ctx, userID)
}

func (s *Service) Add(ctx context.Context, userID int64, data CreateTransaction) (_ int64, resultErr error) {
	defer logging.Track(ctx, "transaction.service", "create", nil)(&resultErr)
	return s.repo.Add(ctx, userID, data)
}

func (s *Service) Delete(ctx context.Context, userID, id int64) (resultErr error) {
	defer logging.Track(ctx, "transaction.service", "delete", deleteFailure)(&resultErr)
	return s.repo.Delete(ctx, userID, id)
}

func (s *Service) ValidateCreateInput(ctx context.Context, data CreateTransaction) (resultErr error) {
	defer logging.Track(ctx, "transaction.service", "validate_create", logging.InvalidInput)(&resultErr)
	if !data.TypeID.valid() {
		return errors.New("type must be income or expense")
	}
	if !data.CurrencyID.valid() {
		return errors.New("currency must be RSD, EUR, or USD")
	}
	if !valueFormat.MatchString(data.Value) || strings.Trim(data.Value, "0.") == "" {
		return errors.New("amount must be positive with up to 15 digits before the decimal point and 4 after it")
	}
	if !validDate(data.Date) {
		return errors.New("date must be a valid YYYY-MM-DD date")
	}
	if data.TypeID != Expense && len(data.CategoryNames) > 0 {
		return errors.New("categories can only be added to expenses")
	}
	for _, name := range data.CategoryNames {
		name = strings.TrimSpace(name)
		if name == "" || utf8.RuneCountInString(name) > 80 || strings.ContainsRune(name, 0) {
			return errors.New("category names must contain 1 to 80 characters and cannot contain NUL")
		}
	}
	if source := data.Source; source != nil {
		if data.TypeID != Income {
			return errors.New("a source can only be added to income")
		}
		if (source.Name == nil) == (source.PersonID == nil) {
			return errors.New("provide one source name or person")
		}
		if source.Name != nil {
			name := strings.TrimSpace(*source.Name)
			if name == "" || utf8.RuneCountInString(name) > 80 || strings.ContainsRune(name, 0) {
				return errors.New("source names must contain 1 to 80 characters and cannot contain NUL")
			}
		}
		if source.PersonID != nil && (*source.PersonID <= 0 || *source.PersonID > math.MaxInt32) {
			return errors.New("invalid source person ID")
		}
	}
	if data.DebtPersonID != nil && (*data.DebtPersonID <= 0 || *data.DebtPersonID > math.MaxInt32) {
		return errors.New("invalid debt person ID")
	}
	return nil
}

func (s *Service) ValidateSearchParams(ctx context.Context, params SearchParams) (resultErr error) {
	defer logging.Track(ctx, "transaction.service", "validate_search", logging.InvalidInput)(&resultErr)
	if params.TypeID != nil && !params.TypeID.valid() {
		return errors.New("type must be income or expense")
	}
	if params.CurrencyID != nil && !params.CurrencyID.valid() {
		return errors.New("currency must be RSD, EUR, or USD")
	}
	if params.DateFrom != nil && !validDate(*params.DateFrom) {
		return errors.New("start date must be a valid YYYY-MM-DD date")
	}
	if params.DateTo != nil && !validDate(*params.DateTo) {
		return errors.New("end date must be a valid YYYY-MM-DD date")
	}
	if params.DateFrom != nil && params.DateTo != nil && *params.DateFrom > *params.DateTo {
		return errors.New("start date must be on or before the end date")
	}
	return nil
}

func (id TypeID) valid() bool {
	return id == Income || id == Expense
}

func (id CurrencyID) valid() bool {
	return id == RSD || id == EUR || id == USD
}

func validDate(value string) bool {
	date, err := time.Parse(time.DateOnly, value)
	return err == nil && date.Year() > 0 && date.Format(time.DateOnly) == value
}

func deleteFailure(err error) (slog.Level, string) {
	if errors.Is(err, errNotFound) {
		return slog.LevelInfo, "not_found"
	}
	return logging.Failure(err)
}
