package transaction

import "time"

type TypeID int16

const (
	Income  TypeID = 1
	Expense TypeID = 2
)

type CurrencyID int16

// Currency IDs use the ISO 4217 numeric codes.
const (
	EUR CurrencyID = 978
	RSD CurrencyID = 941
	USD CurrencyID = 840
)

type CreateTransaction struct {
	TypeID        TypeID           `json:"type_id"`
	CurrencyID    CurrencyID       `json:"currency_id"`
	Value         string           `json:"value"`
	Date          string           `json:"date"`
	CategoryNames []string         `json:"category_names,omitempty"`
	Source        *SourceSelection `json:"source,omitempty"`
	DebtPersonID  *int64           `json:"debt_person_id,omitempty"`
}

type Transaction struct {
	ID int64 `json:"id"`
	CreateTransaction
	CreatedAt      time.Time `json:"created_at"`
	Categories     []string  `json:"categories"`
	SourceName     *string   `json:"source_name"`
	DebtPersonName *string   `json:"debt_person_name"`
}

type SourceSelection struct {
	Name     *string `json:"name,omitempty"`
	PersonID *int64  `json:"person_id,omitempty"`
}

type Source struct {
	Name     string `json:"name"`
	PersonID *int64 `json:"person_id"`
}

type SearchParams struct {
	TypeID     *TypeID     `json:"type_id"`
	CurrencyID *CurrencyID `json:"currency_id"`
	DateFrom   *string     `json:"date_from"`
	DateTo     *string     `json:"date_to"`
}

type CurrencyBalances struct {
	RSD string `json:"rsd"`
	EUR string `json:"eur"`
	USD string `json:"usd"`
}

type AppliedRate struct {
	Currency string `json:"currency"`
	Date     string `json:"date"`
}

type Balance struct {
	Currencies CurrencyBalances `json:"currencies"`
	TotalRSD   *string          `json:"total_rsd"`
	Rates      []AppliedRate    `json:"rates,omitempty"`
}
