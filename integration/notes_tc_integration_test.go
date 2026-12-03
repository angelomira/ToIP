package integration

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"pz16/internal/db"
	"pz16/internal/httpapi"
	"pz16/internal/repo"
	"pz16/internal/service"
)

func withPostgres(t *testing.T) (dsn string, term func()) {
	t.Helper()
	ctx := context.Background()

	pg, err := postgres.Run(ctx, "postgres:16-alpine",
		postgres.WithDatabase("notes_test"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second),
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	host, _ := pg.Host(ctx)
	port, _ := pg.MappedPort(ctx, "5432")
	dsn = fmt.Sprintf("postgres://test:test@%s:%s/notes_test?sslmode=disable",
		host, port.Port())

	return dsn, func() {
		_ = testcontainers.TerminateContainer(pg)
	}
}

func Test_CreateAndGet_withTC(t *testing.T) {
	dsn, stop := withPostgres(t)
	defer stop()

	dbx, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	db.MustApplyMigrations(dbx)

	_, err = dbx.Exec(`TRUNCATE TABLE notes RESTART IDENTITY CASCADE`)
	if err != nil {
		t.Fatal(err)
	}

	r := gin.Default()
	svc := service.Service{Notes: repo.NoteRepo{DB: dbx}}
	httpapi.Router{Svc: &svc}.Register(r)
	srv := httptest.NewServer(r)
	defer srv.Close()

	// Create
	resp, err := http.Post(srv.URL+"/notes", "application/json",
		strings.NewReader(`{"title":"Hello","content":"World"}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status=%d, want=201", resp.StatusCode)
	}

	var created map[string]any
	b, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	_ = json.Unmarshal(b, &created)
	id := int64(created["id"].(float64))

	// Get
	resp2, err := http.Get(fmt.Sprintf("%s/notes/%d", srv.URL, id))
	if err != nil {
		t.Fatal(err)
	}
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("status=%d, want=200", resp2.StatusCode)
	}
}