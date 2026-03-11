package tests

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/mizmorr/task_system/internal/app"
	"github.com/mizmorr/task_system/internal/app/config"
	"github.com/mizmorr/task_system/internal/httpapi"
	"github.com/stretchr/testify/require"
	tcmysql "github.com/testcontainers/testcontainers-go/modules/mysql"
	"github.com/testcontainers/testcontainers-go/modules/redis"
)

type TestEnv struct {
	BaseURL      string
	HTTPClient   *http.Client
	mysqlCleanup func()
	redisCleanup func()
	appCancel    context.CancelFunc
}

func (e *TestEnv) Cleanup() {
	if e.appCancel != nil {
		e.appCancel()
	}
	if e.mysqlCleanup != nil {
		e.mysqlCleanup()
	}
	if e.redisCleanup != nil {
		e.redisCleanup()
	}
}

func setupTestEnv(t *testing.T) *TestEnv {
	ctx := context.Background()

	// 1. Setup MySQL
	mysqlContainer, err := tcmysql.Run(ctx,
		"mysql:8",
		tcmysql.WithDatabase("testdb"),
		tcmysql.WithUsername("test"),
		tcmysql.WithPassword("test"),
	)
	require.NoError(t, err)

	mysqlHost, err := mysqlContainer.Host(ctx)
	require.NoError(t, err)
	mysqlPort, err := mysqlContainer.MappedPort(ctx, "3306")
	require.NoError(t, err)

	// 2. Run migrations
	dsn := fmt.Sprintf("test:test@tcp(%s:%s)/testdb?multiStatements=true", mysqlHost, mysqlPort.Port())
	db, err := sql.Open("mysql", dsn)
	require.NoError(t, err)

	driver, err := mysql.WithInstance(db, &mysql.Config{})
	require.NoError(t, err)

	m, err := migrate.NewWithDatabaseInstance(
		"file://../migrations",
		"mysql",
		driver,
	)
	require.NoError(t, err)

	err = m.Up()
	require.NoError(t, err)

	// 3. Setup Redis
	redisContainer, err := redis.Run(ctx,
		"redis:7-alpine",
	)
	require.NoError(t, err)

	redisHost, err := redisContainer.Host(ctx)
	require.NoError(t, err)
	redisPort, err := redisContainer.MappedPort(ctx, "6379")
	require.NoError(t, err)

	// 4. Setup config
	cfg := &config.Config{
		Db: config.DbConfig{
			Host:            mysqlHost,
			Port:            mustAtoi(mysqlPort.Port()),
			User:            "test",
			Password:        "test",
			DBName:          "testdb",
			MaxOpenConns:    10,
			ConnMaxIdleTime: 5 * time.Minute,
		},
		Redis: config.RedisConfig{
			Addr:     fmt.Sprintf("%s:%s", redisHost, redisPort.Port()),
			Password: "",
			DB:       0,
			PoolSize: 10,
		},
		JWT: config.JWTConfig{
			Secret: "test-secret",
			TTL:    24 * time.Hour,
		},
		LogLevel:        "info",
		Host:            "127.0.0.1",
		Port:            "8080",
		ShutdownTimeout: 5 * time.Second,
	}

	// 5. Start application
	appCtx, appCancel := context.WithCancel(context.Background())
	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	log := slog.New(handler)

	application := app.NewApp(cfg, log)

	// Run app in background without blocking
	go func() {
		if err := application.Run(appCtx); err != nil {
			log.Error("Application error", "error", err)
		}
	}()

	baseURL := fmt.Sprintf("http://%s:%s", cfg.Host, cfg.Port)

	// Wait for server to start with retries
	client := &http.Client{Timeout: 1 * time.Second}
	maxRetries := 30
	retryDelay := 500 * time.Millisecond

	serverReady := false
	for i := 0; i < maxRetries; i++ {
		resp, err := client.Get(baseURL + "/api/v1/login")
		if err == nil {
			resp.Body.Close()
			serverReady = true
			break
		}
		time.Sleep(retryDelay)
	}

	require.True(t, serverReady, "Server did not start in time")

	mysqlCleanup := func() {
		db.Close()
		_ = mysqlContainer.Terminate(ctx)
	}

	redisCleanup := func() {
		_ = redisContainer.Terminate(ctx)
	}

	return &TestEnv{
		BaseURL:      baseURL,
		HTTPClient:   &http.Client{Timeout: 10 * time.Second},
		mysqlCleanup: mysqlCleanup,
		redisCleanup: redisCleanup,
		appCancel:    appCancel,
	}
}

func mustAtoi(s string) int {
	var i int
	fmt.Sscanf(s, "%d", &i)
	return i
}

// Helper functions for API calls

func (e *TestEnv) Register(t *testing.T, name, email, password string) *httpapi.UserResponse {
	reqBody := httpapi.RegisterRequest{
		Name:     name,
		Email:    email,
		Password: password,
	}

	body, _ := json.Marshal(reqBody)
	resp, err := e.HTTPClient.Post(
		e.BaseURL+"/api/v1/register",
		"application/json",
		bytes.NewBuffer(body),
	)
	require.NoError(t, err)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		// Read error response
		var errBody bytes.Buffer
		errBody.ReadFrom(resp.Body)
		t.Logf("Register failed with status %d: %s", resp.StatusCode, errBody.String())
	}

	require.Equal(t, http.StatusCreated, resp.StatusCode, "Failed to register user")

	var user httpapi.UserResponse
	err = json.NewDecoder(resp.Body).Decode(&user)
	require.NoError(t, err)

	return &user
}

func (e *TestEnv) Login(t *testing.T, email, password string) string {
	reqBody := httpapi.LoginRequest{
		Email:    email,
		Password: password,
	}

	body, _ := json.Marshal(reqBody)
	resp, err := e.HTTPClient.Post(
		e.BaseURL+"/api/v1/login",
		"application/json",
		bytes.NewBuffer(body),
	)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode, "Failed to login")

	var loginResp httpapi.LoginResponse
	err = json.NewDecoder(resp.Body).Decode(&loginResp)
	require.NoError(t, err)

	return loginResp.Token
}

func (e *TestEnv) CreateTeam(t *testing.T, token, name, description string) *httpapi.TeamResponse {
	reqBody := httpapi.TeamCreate{
		Name:        name,
		Description: httpapi.NewOptString(description),
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", e.BaseURL+"/api/v1/teams", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := e.HTTPClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, http.StatusCreated, resp.StatusCode, "Failed to create team")

	var team httpapi.TeamResponse
	err = json.NewDecoder(resp.Body).Decode(&team)
	require.NoError(t, err)

	return &team
}

func (e *TestEnv) CreateTask(t *testing.T, token string, task *httpapi.TaskCreate) *httpapi.TaskResponse {
	body, _ := json.Marshal(task)
	req, _ := http.NewRequest("POST", e.BaseURL+"/api/v1/tasks", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := e.HTTPClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, http.StatusCreated, resp.StatusCode, "Failed to create task")

	var taskResp httpapi.TaskResponse
	err = json.NewDecoder(resp.Body).Decode(&taskResp)
	require.NoError(t, err)

	return &taskResp
}

func (e *TestEnv) UpdateTaskStatus(t *testing.T, token string, taskID string, status string) *httpapi.TaskResponse {
	reqBody := httpapi.TaskStatusUpdate{
		Status: httpapi.TaskStatus(status),
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("PATCH", e.BaseURL+"/api/v1/tasks/"+taskID+"/status", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := e.HTTPClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode, "Failed to update task status")

	var taskResp httpapi.TaskResponse
	err = json.NewDecoder(resp.Body).Decode(&taskResp)
	require.NoError(t, err)

	return &taskResp
}

func (e *TestEnv) GetTask(t *testing.T, token string, taskID string) *httpapi.TaskResponse {
	req, _ := http.NewRequest("GET", e.BaseURL+"/api/v1/tasks/"+taskID, nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := e.HTTPClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode, "Failed to get task")

	var taskResp httpapi.TaskResponse
	err = json.NewDecoder(resp.Body).Decode(&taskResp)
	require.NoError(t, err)

	return &taskResp
}
