package transaction

import (
	"api/internal/logging"
	"context"
	"errors"
	"log/slog"
	"regexp"
	"strings"
	"time"
)

var (
	errNotFound = errors.New("transaction not found")
	valueFormat = regexp.MustCompile(`^(0|[1-9][0-9]{0,14})(\.[0-9]{1,4})?$`)
)

type IRepository interface {
	Search(ctx context.Context, userID int64, params SearchParams) ([]Transaction, error)
	Add(ctx context.Context, userID int64, data CreateTransaction) (int64, error)
	Delete(ctx context.Context, userID, id int64) error
}

type Service struct {
	repo IRepository
}

func NewService(repo IRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Search(ctx context.Context, userID int64, params SearchParams) (_ []Transaction, resultErr error) {
	defer logging.Track(ctx, "transaction.service", "search", nil)(&resultErr)
	return s.repo.Search(ctx, userID, params)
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
