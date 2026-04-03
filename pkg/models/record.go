package models

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type RecordType string

const (
	RecordTypeIncome  RecordType = "income"
	RecordTypeExpense RecordType = "expense"
)

type RecordCategory string

const (
	CategorySalary        RecordCategory = "salary"
	CategoryFood          RecordCategory = "food"
	CategoryRent          RecordCategory = "rent"
	CategoryUtilities     RecordCategory = "utilities"
	CategoryTransport     RecordCategory = "transport"
	CategoryHealthcare    RecordCategory = "healthcare"
	CategoryEntertainment RecordCategory = "entertainment"
	CategoryInvestment    RecordCategory = "investment"
	CategoryOther         RecordCategory = "other"
)

// FinancialRecord stores transaction-like financial entries.
type FinancialRecord struct {
	ID        uuid.UUID       `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    uuid.UUID       `json:"user_id" gorm:"type:uuid;not null;index"`
	Amount    decimal.Decimal `json:"amount" gorm:"type:numeric(20,4);not null"`
	Type      RecordType      `json:"type" gorm:"type:varchar(20);not null;index:idx_financial_records_type"`
	Category  RecordCategory  `json:"category" gorm:"type:varchar(50);not null;index:idx_financial_records_category"`
	Date      time.Time       `json:"date" gorm:"not null;index:idx_financial_records_date"`
	Notes     string          `json:"notes" gorm:"type:text"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
	DeletedAt gorm.DeletedAt  `json:"-" gorm:"index"`

	User User `json:"-" gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
}

func (r *FinancialRecord) BeforeCreate(_ *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	r.Type = RecordType(strings.ToLower(strings.TrimSpace(string(r.Type))))
	r.Category = RecordCategory(strings.ToLower(strings.TrimSpace(string(r.Category))))
	return nil
}

func IsValidRecordType(recordType RecordType) bool {
	switch recordType {
	case RecordTypeIncome, RecordTypeExpense:
		return true
	default:
		return false
	}
}

func IsValidRecordCategory(category RecordCategory) bool {
	switch category {
	case CategorySalary,
		CategoryFood,
		CategoryRent,
		CategoryUtilities,
		CategoryTransport,
		CategoryHealthcare,
		CategoryEntertainment,
		CategoryInvestment,
		CategoryOther:
		return true
	default:
		return false
	}
}
