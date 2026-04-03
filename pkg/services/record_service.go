package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/1107-adishjain/finguard/pkg/models"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

var (
	ErrRecordNotFound        = errors.New("financial record not found")
	ErrInvalidRecordType     = errors.New("invalid record type")
	ErrInvalidRecordCategory = errors.New("invalid record category")
)

type RecordService struct {
	db *gorm.DB
}

func NewRecordService(db *gorm.DB) *RecordService {
	return &RecordService{db: db}
}

type CreateRecordInput struct {
	UserID   uuid.UUID
	Amount   decimal.Decimal
	Type     models.RecordType
	Category models.RecordCategory
	Date     time.Time
	Notes    string
}

type UpdateRecordInput struct {
	Amount   decimal.Decimal
	Type     models.RecordType
	Category models.RecordCategory
	Date     time.Time
	Notes    string
}

type ListRecordsParams struct {
	Page      int
	Limit     int
	StartDate *time.Time
	EndDate   *time.Time
	Type      *models.RecordType
	Category  *models.RecordCategory
	Query     string
}

type ListRecordsResult struct {
	Records []models.FinancialRecord
	Total   int64
	Page    int
	Limit   int
}

func (s *RecordService) Create(ctx context.Context, input CreateRecordInput) (*models.FinancialRecord, error) {
	if !models.IsValidRecordType(input.Type) {
		return nil, ErrInvalidRecordType
	}
	if !models.IsValidRecordCategory(input.Category) {
		return nil, ErrInvalidRecordCategory
	}

	record := &models.FinancialRecord{
		UserID:   input.UserID,
		Amount:   input.Amount,
		Type:     input.Type,
		Category: input.Category,
		Date:     input.Date,
		Notes:    strings.TrimSpace(input.Notes),
	}

	if err := s.db.WithContext(ctx).Create(record).Error; err != nil {
		return nil, fmt.Errorf("failed to create record: %w", err)
	}
	return record, nil
}

func (s *RecordService) GetByID(ctx context.Context, id uuid.UUID) (*models.FinancialRecord, error) {
	var record models.FinancialRecord
	if err := s.db.WithContext(ctx).First(&record, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRecordNotFound
		}
		return nil, fmt.Errorf("failed to fetch record: %w", err)
	}
	return &record, nil
}

func (s *RecordService) Update(ctx context.Context, id uuid.UUID, input UpdateRecordInput) (*models.FinancialRecord, error) {
	if !models.IsValidRecordType(input.Type) {
		return nil, ErrInvalidRecordType
	}
	if !models.IsValidRecordCategory(input.Category) {
		return nil, ErrInvalidRecordCategory
	}

	record, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	record.Amount = input.Amount
	record.Type = input.Type
	record.Category = input.Category
	record.Date = input.Date
	record.Notes = strings.TrimSpace(input.Notes)

	if err := s.db.WithContext(ctx).Save(record).Error; err != nil {
		return nil, fmt.Errorf("failed to update record: %w", err)
	}
	return record, nil
}

func (s *RecordService) Delete(ctx context.Context, id uuid.UUID) error {
	record, err := s.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if err := s.db.WithContext(ctx).Delete(record).Error; err != nil {
		return fmt.Errorf("failed to delete record: %w", err)
	}
	return nil
}

func (s *RecordService) ListRecords(ctx context.Context, params ListRecordsParams) (*ListRecordsResult, error) {
	page := params.Page
	limit := params.Limit
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	query := s.db.WithContext(ctx).Model(&models.FinancialRecord{})

	if params.StartDate != nil {
		query = query.Where("date >= ?", *params.StartDate)
	}
	if params.EndDate != nil {
		query = query.Where("date <= ?", *params.EndDate)
	}
	if params.Type != nil {
		query = query.Where("type = ?", *params.Type)
	}
	if params.Category != nil {
		query = query.Where("category = ?", *params.Category)
	}
	if q := strings.TrimSpace(params.Query); q != "" {
		like := "%" + q + "%"
		query = query.Where("notes ILIKE ? OR category ILIKE ?", like, like)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("failed to count records: %w", err)
	}

	var records []models.FinancialRecord
	offset := (page - 1) * limit
	if err := query.Order("date DESC").Order("created_at DESC").Offset(offset).Limit(limit).Find(&records).Error; err != nil {
		return nil, fmt.Errorf("failed to list records: %w", err)
	}

	return &ListRecordsResult{
		Records: records,
		Total:   total,
		Page:    page,
		Limit:   limit,
	}, nil
}
