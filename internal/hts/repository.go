package hts

import (
	"context"
	"database/sql"
	"errors"
)

var ErrNotFound = errors.New("hts code not found")

type Commodity struct {
	HTSNumber         string `json:"htsNumber"`
	Description       string `json:"description"`
	Chapter           string `json:"chapter"`
	Heading           string `json:"heading"`
	Subheading        string `json:"subheading"`
	HTS8              string `json:"hts8"`
	UnitOfQuantity    string `json:"unitOfQuantity"`
	GeneralRateOfDuty string `json:"generalRateOfDuty"`
	SpecialRateOfDuty string `json:"specialRateOfDuty"`
	Column2RateOfDuty string `json:"column2RateOfDuty"`
	QuotaQuantity     string `json:"quotaQuantity"`
	AdditionalDuties  string `json:"additionalDuties"`
	IsDeclarable      bool   `json:"isDeclarable"`
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

const lookupSQL = `
select
  coalesce(hts_number, '') as hts_number,
  coalesce(description, '') as description,
  coalesce(chapter, '') as chapter,
  coalesce(heading, '') as heading,
  coalesce(subheading, '') as subheading,
  coalesce(hts8, '') as hts8,
  coalesce(unit_of_quantity, '') as unit_of_quantity,
  coalesce(general_rate_of_duty, '') as general_rate_of_duty,
  coalesce(special_rate_of_duty, '') as special_rate_of_duty,
  coalesce(column2_rate_of_duty, '') as column2_rate_of_duty,
  coalesce(quota_quantity, '') as quota_quantity,
  coalesce(additional_duties, '') as additional_duties,
  coalesce(is_declarable, false) as is_declarable
from hts_code
where hts_digits = ?
limit 1;
`

func (r *Repository) FindByDigits(ctx context.Context, digits string) (*Commodity, error) {
	row := r.db.QueryRowContext(ctx, lookupSQL, digits)
	c := &Commodity{}
	err := row.Scan(
		&c.HTSNumber,
		&c.Description,
		&c.Chapter,
		&c.Heading,
		&c.Subheading,
		&c.HTS8,
		&c.UnitOfQuantity,
		&c.GeneralRateOfDuty,
		&c.SpecialRateOfDuty,
		&c.Column2RateOfDuty,
		&c.QuotaQuantity,
		&c.AdditionalDuties,
		&c.IsDeclarable,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}
