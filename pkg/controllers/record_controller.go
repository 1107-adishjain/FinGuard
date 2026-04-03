package controllers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/1107-adishjain/finguard/pkg/models"
	"github.com/1107-adishjain/finguard/pkg/services"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type RecordController struct {
	recordService *services.RecordService
	validate      *validator.Validate
}

type createRecordRequest struct {
	UserID   string `json:"user_id" validate:"required,uuid"`
	Amount   string `json:"amount" validate:"required"`
	Type     string `json:"type" validate:"required,oneof=income expense"`
	Category string `json:"category" validate:"required,oneof=salary food rent utilities transport healthcare entertainment investment other"`
	Date     string `json:"date" validate:"required"`
	Notes    string `json:"notes" validate:"max=2000"`
}

type updateRecordRequest struct {
	Amount   string `json:"amount" validate:"required"`
	Type     string `json:"type" validate:"required,oneof=income expense"`
	Category string `json:"category" validate:"required,oneof=salary food rent utilities transport healthcare entertainment investment other"`
	Date     string `json:"date" validate:"required"`
	Notes    string `json:"notes" validate:"max=2000"`
}

type recordResponse struct {
	ID        string                `json:"id"`
	UserID    string                `json:"user_id"`
	Amount    string                `json:"amount"`
	Type      models.RecordType     `json:"type"`
	Category  models.RecordCategory `json:"category"`
	Date      string                `json:"date"`
	Notes     string                `json:"notes"`
	CreatedAt string                `json:"created_at"`
	UpdatedAt string                `json:"updated_at"`
}

func NewRecordController(recordService *services.RecordService) *RecordController {
	return &RecordController{
		recordService: recordService,
		validate:      validator.New(),
	}
}

func (rc *RecordController) Create(c *gin.Context) {
	var req createRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid request payload", err.Error())
		return
	}
	if err := rc.validate.Struct(req); err != nil {
		writeError(c, http.StatusBadRequest, "validation failed", validationDetails(err))
		return
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		writeError(c, http.StatusBadRequest, "validation failed", "user_id must be a valid UUID")
		return
	}
	amount, err := decimal.NewFromString(strings.TrimSpace(req.Amount))
	if err != nil {
		writeError(c, http.StatusBadRequest, "validation failed", "amount must be a valid decimal string")
		return
	}
	date, err := parseRecordDate(req.Date)
	if err != nil {
		writeError(c, http.StatusBadRequest, "validation failed", "date must be RFC3339 or YYYY-MM-DD")
		return
	}

	record, err := rc.recordService.Create(c.Request.Context(), services.CreateRecordInput{
		UserID:   userID,
		Amount:   amount,
		Type:     models.RecordType(req.Type),
		Category: models.RecordCategory(req.Category),
		Date:     date,
		Notes:    req.Notes,
	})
	if err != nil {
		rc.handleRecordError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": toRecordResponse(record)})
}

func (rc *RecordController) ListRecords(c *gin.Context) {
	page := 1
	limit := 20
	if pageStr := strings.TrimSpace(c.Query("page")); pageStr != "" {
		parsedPage, err := strconv.Atoi(pageStr)
		if err != nil || parsedPage <= 0 {
			writeError(c, http.StatusBadRequest, "validation failed", "page must be a positive integer")
			return
		}
		page = parsedPage
	}
	if limitStr := strings.TrimSpace(c.Query("limit")); limitStr != "" {
		parsedLimit, err := strconv.Atoi(limitStr)
		if err != nil || parsedLimit <= 0 {
			writeError(c, http.StatusBadRequest, "validation failed", "limit must be a positive integer")
			return
		}
		limit = parsedLimit
	}

	params := services.ListRecordsParams{Page: page, Limit: limit, Query: c.Query("query")}

	if startDateRaw := strings.TrimSpace(c.Query("startDate")); startDateRaw != "" {
		startDate, err := parseRecordDate(startDateRaw)
		if err != nil {
			writeError(c, http.StatusBadRequest, "validation failed", "startDate must be RFC3339 or YYYY-MM-DD")
			return
		}
		params.StartDate = &startDate
	}
	if endDateRaw := strings.TrimSpace(c.Query("endDate")); endDateRaw != "" {
		endDate, err := parseRecordDate(endDateRaw)
		if err != nil {
			writeError(c, http.StatusBadRequest, "validation failed", "endDate must be RFC3339 or YYYY-MM-DD")
			return
		}
		params.EndDate = &endDate
	}
	if typeRaw := strings.TrimSpace(strings.ToLower(c.Query("type"))); typeRaw != "" {
		recordType := models.RecordType(typeRaw)
		if !models.IsValidRecordType(recordType) {
			writeError(c, http.StatusBadRequest, "validation failed", "type must be one of: income, expense")
			return
		}
		params.Type = &recordType
	}
	if categoryRaw := strings.TrimSpace(strings.ToLower(c.Query("category"))); categoryRaw != "" {
		category := models.RecordCategory(categoryRaw)
		if !models.IsValidRecordCategory(category) {
			writeError(c, http.StatusBadRequest, "validation failed", "invalid category filter")
			return
		}
		params.Category = &category
	}

	result, err := rc.recordService.ListRecords(c.Request.Context(), params)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "failed to list records", err.Error())
		return
	}

	items := make([]recordResponse, 0, len(result.Records))
	for _, record := range result.Records {
		items = append(items, toRecordResponse(&record))
	}

	c.JSON(http.StatusOK, gin.H{
		"data": items,
		"pagination": gin.H{
			"page":  result.Page,
			"limit": result.Limit,
			"total": result.Total,
		},
	})
}

func (rc *RecordController) GetByID(c *gin.Context) {
	recordID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeError(c, http.StatusBadRequest, "validation failed", "id must be a valid UUID")
		return
	}

	record, err := rc.recordService.GetByID(c.Request.Context(), recordID)
	if err != nil {
		rc.handleRecordError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": toRecordResponse(record)})
}

func (rc *RecordController) Update(c *gin.Context) {
	recordID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeError(c, http.StatusBadRequest, "validation failed", "id must be a valid UUID")
		return
	}

	var req updateRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid request payload", err.Error())
		return
	}
	if err := rc.validate.Struct(req); err != nil {
		writeError(c, http.StatusBadRequest, "validation failed", validationDetails(err))
		return
	}

	amount, err := decimal.NewFromString(strings.TrimSpace(req.Amount))
	if err != nil {
		writeError(c, http.StatusBadRequest, "validation failed", "amount must be a valid decimal string")
		return
	}
	date, err := parseRecordDate(req.Date)
	if err != nil {
		writeError(c, http.StatusBadRequest, "validation failed", "date must be RFC3339 or YYYY-MM-DD")
		return
	}

	record, err := rc.recordService.Update(c.Request.Context(), recordID, services.UpdateRecordInput{
		Amount:   amount,
		Type:     models.RecordType(req.Type),
		Category: models.RecordCategory(req.Category),
		Date:     date,
		Notes:    req.Notes,
	})
	if err != nil {
		rc.handleRecordError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": toRecordResponse(record)})
}

func (rc *RecordController) Delete(c *gin.Context) {
	recordID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeError(c, http.StatusBadRequest, "validation failed", "id must be a valid UUID")
		return
	}

	if err := rc.recordService.Delete(c.Request.Context(), recordID); err != nil {
		rc.handleRecordError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "record deleted successfully"})
}

func (rc *RecordController) handleRecordError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrRecordNotFound):
		writeError(c, http.StatusNotFound, "record not found", err.Error())
	case errors.Is(err, services.ErrInvalidRecordType), errors.Is(err, services.ErrInvalidRecordCategory):
		writeError(c, http.StatusBadRequest, "validation failed", err.Error())
	default:
		writeError(c, http.StatusInternalServerError, "record operation failed", err.Error())
	}
}

func parseRecordDate(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		return parsed.UTC(), nil
	}
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return time.Time{}, err
	}
	return parsed.UTC(), nil
}

func toRecordResponse(record *models.FinancialRecord) recordResponse {
	return recordResponse{
		ID:        record.ID.String(),
		UserID:    record.UserID.String(),
		Amount:    record.Amount.StringFixedBank(2),
		Type:      record.Type,
		Category:  record.Category,
		Date:      record.Date.UTC().Format(time.RFC3339),
		Notes:     record.Notes,
		CreatedAt: record.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: record.UpdatedAt.UTC().Format(time.RFC3339),
	}
}
