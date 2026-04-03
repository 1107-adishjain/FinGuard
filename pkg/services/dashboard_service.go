package services

import (
	"context"
	"fmt"

	"github.com/1107-adishjain/finguard/pkg/models"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type DashboardService struct {
	db *gorm.DB
}

func NewDashboardService(db *gorm.DB) *DashboardService {
	return &DashboardService{db: db}
}

type CategoryTotal struct {
	Category string          `json:"category"`
	Income   decimal.Decimal `json:"income"`
	Expense  decimal.Decimal `json:"expense"`
	Net      decimal.Decimal `json:"net"`
}

type TrendPoint struct {
	Period       string          `json:"period"`
	TotalIncome  decimal.Decimal `json:"total_income"`
	TotalExpense decimal.Decimal `json:"total_expense"`
	NetBalance   decimal.Decimal `json:"net_balance"`
}

type DashboardSummary struct {
	TotalIncome    decimal.Decimal          `json:"total_income"`
	TotalExpenses  decimal.Decimal          `json:"total_expenses"`
	NetBalance     decimal.Decimal          `json:"net_balance"`
	CategoryTotals []CategoryTotal          `json:"category_totals"`
	RecentActivity []models.FinancialRecord `json:"recent_activity"`
	MonthlyTrends  []TrendPoint             `json:"monthly_trends"`
	WeeklyTrends   []TrendPoint             `json:"weekly_trends"`
}

type totalsRow struct {
	TotalIncome   decimal.Decimal `gorm:"column:total_income"`
	TotalExpenses decimal.Decimal `gorm:"column:total_expenses"`
}

type categoryRow struct {
	Category string          `gorm:"column:category"`
	Income   decimal.Decimal `gorm:"column:income"`
	Expense  decimal.Decimal `gorm:"column:expense"`
}

type trendRow struct {
	Period       string          `gorm:"column:period"`
	TotalIncome  decimal.Decimal `gorm:"column:total_income"`
	TotalExpense decimal.Decimal `gorm:"column:total_expense"`
}

func (s *DashboardService) GetSummary(ctx context.Context) (*DashboardSummary, error) {
	summary := &DashboardSummary{}

	var totals totalsRow
	if err := s.db.WithContext(ctx).
		Model(&models.FinancialRecord{}).
		Select(`
			COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE 0 END), 0) AS total_income,
			COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END), 0) AS total_expenses
		`).
		Scan(&totals).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch totals: %w", err)
	}

	summary.TotalIncome = totals.TotalIncome
	summary.TotalExpenses = totals.TotalExpenses
	summary.NetBalance = totals.TotalIncome.Sub(totals.TotalExpenses)

	var categoryRows []categoryRow
	if err := s.db.WithContext(ctx).
		Model(&models.FinancialRecord{}).
		Select(`
			category,
			COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE 0 END), 0) AS income,
			COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END), 0) AS expense
		`).
		Group("category").
		Order("category ASC").
		Scan(&categoryRows).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch category totals: %w", err)
	}

	summary.CategoryTotals = make([]CategoryTotal, 0, len(categoryRows))
	for _, row := range categoryRows {
		summary.CategoryTotals = append(summary.CategoryTotals, CategoryTotal{
			Category: row.Category,
			Income:   row.Income,
			Expense:  row.Expense,
			Net:      row.Income.Sub(row.Expense),
		})
	}

	if err := s.db.WithContext(ctx).
		Model(&models.FinancialRecord{}).
		Order("date DESC").
		Order("created_at DESC").
		Limit(10).
		Find(&summary.RecentActivity).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch recent activity: %w", err)
	}

	monthly, err := s.fetchTrends(ctx, "month")
	if err != nil {
		return nil, err
	}
	weekly, err := s.fetchTrends(ctx, "week")
	if err != nil {
		return nil, err
	}

	summary.MonthlyTrends = monthly
	summary.WeeklyTrends = weekly

	return summary, nil
}

func (s *DashboardService) fetchTrends(ctx context.Context, interval string) ([]TrendPoint, error) {
	var rows []trendRow
	if err := s.db.WithContext(ctx).
		Model(&models.FinancialRecord{}).
		Select(fmt.Sprintf(`
			TO_CHAR(DATE_TRUNC('%s', date), 'YYYY-MM-DD') AS period,
			COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE 0 END), 0) AS total_income,
			COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END), 0) AS total_expense
		`, interval)).
		Group(fmt.Sprintf("DATE_TRUNC('%s', date)", interval)).
		Order(fmt.Sprintf("DATE_TRUNC('%s', date) ASC", interval)).
		Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch %s trends: %w", interval, err)
	}

	points := make([]TrendPoint, 0, len(rows))
	for _, row := range rows {
		points = append(points, TrendPoint{
			Period:       row.Period,
			TotalIncome:  row.TotalIncome,
			TotalExpense: row.TotalExpense,
			NetBalance:   row.TotalIncome.Sub(row.TotalExpense),
		})
	}

	return points, nil
}
