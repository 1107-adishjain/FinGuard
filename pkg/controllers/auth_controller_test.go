package controllers_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/1107-adishjain/finguard/app"
	"github.com/1107-adishjain/finguard/pkg/config"
	"github.com/1107-adishjain/finguard/pkg/routes"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func Test_RegisterUser_Success(t *testing.T) {
	router, _, err := setupTestApp()
	require.NoError(t, err)

	registerBody := map[string]string{
		"name":     "Test User",
		"email":    fmt.Sprintf("user_%d@example.com", time.Now().UnixNano()),
		"password": "StrongPass@123",
		"role":     "viewer",
	}

	payload, err := json.Marshal(registerBody)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/register", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")

	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)

	assert.Equal(t, http.StatusCreated, res.Code)
}

func Test_Login_Unauthorized(t *testing.T) {
	router, _, err := setupTestApp()
	require.NoError(t, err)

	email := fmt.Sprintf("login_%d@example.com", time.Now().UnixNano())

	registerBody := map[string]string{
		"name":     "Login User",
		"email":    email,
		"password": "StrongPass@123",
		"role":     "viewer",
	}

	registerPayload, err := json.Marshal(registerBody)
	require.NoError(t, err)

	registerReq := httptest.NewRequest(http.MethodPost, "/api/v1/register", bytes.NewReader(registerPayload))
	registerReq.Header.Set("Content-Type", "application/json")

	registerRes := httptest.NewRecorder()
	router.ServeHTTP(registerRes, registerReq)
	require.Equal(t, http.StatusCreated, registerRes.Code)

	loginBody := map[string]string{
		"email":    email,
		"password": "WrongPass@123",
	}

	loginPayload, err := json.Marshal(loginBody)
	require.NoError(t, err)

	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/login", bytes.NewReader(loginPayload))
	loginReq.Header.Set("Content-Type", "application/json")

	loginRes := httptest.NewRecorder()
	router.ServeHTTP(loginRes, loginReq)

	assert.Equal(t, http.StatusUnauthorized, loginRes.Code)
}

func setupTestApp() (*gin.Engine, *gorm.DB, error) {
	gin.SetMode(gin.TestMode)

	if os.Getenv("JWT_SECRET") == "" {
		_ = os.Setenv("JWT_SECRET", "test_jwt_secret_key_min_32_chars_long")
	}

	dsn := fmt.Sprintf("file:auth_test_%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, nil, err
	}

	if err := db.Exec(`
		CREATE TABLE users (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			email TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL,
			role TEXT NOT NULL DEFAULT 'viewer',
			status TEXT NOT NULL DEFAULT 'active',
			created_at DATETIME,
			updated_at DATETIME,
			deleted_at DATETIME
		);
	`).Error; err != nil {
		return nil, nil, err
	}

	if err := db.Exec(`
		CREATE TABLE financial_records (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			amount NUMERIC NOT NULL,
			type TEXT NOT NULL,
			category TEXT NOT NULL,
			date DATETIME NOT NULL,
			notes TEXT,
			created_at DATETIME,
			updated_at DATETIME,
			deleted_at DATETIME
		);
	`).Error; err != nil {
		return nil, nil, err
	}

	cfg := &config.Config{
		GinMode:   gin.TestMode,
		JWTSecret: os.Getenv("JWT_SECRET"),
		PORT:      "8080",
	}

	application := app.New(cfg, db)
	router := routes.SetupRouter(application)

	return router, db, nil
}
