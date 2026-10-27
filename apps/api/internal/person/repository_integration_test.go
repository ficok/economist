package person

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRepositorySearchByName(t *testing.T) {
	dbURL := os.Getenv("TEST_DB_URL")
	if dbURL == "" {
		t.Skip("TEST_DB_URL is not set")
	}

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("connect to db: %v", err)
	}

	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping test db: %v", err)
	}

	name := fmt.Sprintf("IntegrationTest%d", time.Now().UnixNano()%1_000_000_000)

	surname := "TestPerson"

	var id int64
	err = pool.QueryRow(
		ctx,
		`insert into persons (name, surname)
		 values ($1, $2)
		 returning id`,
		name,
		surname,
	).Scan(&id)
	if err != nil {
		t.Fatalf("insert test person: %v", err)
	}

	defer func() {
		_, err := pool.Exec(
			context.Background(),
			`delete from persons where id = $1`,
			id,
		)

		if err != nil {
			t.Errorf("clean up test person: %v", err)
		}
	}()

	repo := NewRepository(pool)
	persons, err := repo.Search(ctx, SearchParams{
		Name:     &name,
		Page:     1,
		PageSize: 10,
	})
	if err != nil {
		t.Fatalf("search persons: %v", err)
	}

	if len(persons) != 1 {
		t.Fatalf("expected 1 person, got %d", len(persons))
	}

	got := persons[0]
	if got.ID != id {
		t.Errorf("expected ID %d, got %d", id, got.ID)
	}

	if got.Name != name {
		t.Errorf("expected name %q, got %q", name, got.Name)
	}

	if got.Surname != surname {
		t.Errorf("expected surname %q, got %q", surname, got.Surname)
	}
}

func newIntegrationPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	databaseURL := os.Getenv("TEST_DB_URL")
	if databaseURL == "" {
		t.Skip("TEST_DB_URL is not set")
	}

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect to test database: %v", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Fatalf("ping test database: %v", err)
	}

	t.Cleanup(pool.Close)

	return pool
}

func TestRepositoryAdd(t *testing.T) {
	pool := newIntegrationPool(t)
	ctx := context.Background()
	repo := NewRepository(pool)

	input := Person{
		Name:    fmt.Sprintf("Add%d", time.Now().UnixNano()%1_000_000_000),
		Surname: "IntegrationTest",
	}

	id, err := repo.Add(ctx, input)
	if err != nil {
		t.Fatalf("add person: %v", err)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(ctx, `DELETE FROM persons WHERE id = $1`, id)
		if err != nil {
			t.Errorf("clean up test person: %v", err)
		}
	})

	if id <= 0 {
		t.Fatalf("expected a positive ID, got %d", id)
	}

	var got Person
	err = pool.QueryRow(
		ctx,
		`SELECT id, name, surname
		 FROM persons WHERE id = $1`,
		id,
	).Scan(
		&got.ID,
		&got.Name,
		&got.Surname,
	)
	if err != nil {
		t.Fatalf("query added person: %v", err)
	}

	if got.Name != input.Name {
		t.Errorf("expected name %q, got %q", input.Name, got.Name)
	}
	if got.Surname != input.Surname {
		t.Errorf("expected surname %q, got %q", input.Surname, got.Surname)
	}
}

func TestRepositoryDelete(t *testing.T) {
	pool := newIntegrationPool(t)
	ctx := context.Background()
	repo := NewRepository(pool)

	input := Person{
		Name:    fmt.Sprintf("Delete%d", time.Now().UnixNano()%1_000_000_000),
		Surname: "IntegrationTest",
	}

	id, err := repo.Add(ctx, input)
	if err != nil {
		t.Fatalf("add person: %v", err)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(ctx, `DELETE FROM persons WHERE id = $1`, id)
		if err != nil {
			t.Errorf("clean up test person: %v", err)
		}
	})

	err = repo.Delete(ctx, id)
	if err != nil {
		t.Fatalf("delete person: %v", err)
	}

	var isDeleted, hasDeletedAt bool
	err = pool.QueryRow(
		ctx,
		`SELECT deleted, deleted_at IS NOT NULL
		 FROM persons WHERE id = $1`,
		id,
	).Scan(&isDeleted, &hasDeletedAt)
	if err != nil {
		t.Fatalf("query deleted person: %v", err)
	}

	if !isDeleted {
		t.Error("expected deleted to be true")
	}
	if !hasDeletedAt {
		t.Error("expected deleted_at to be set")
	}

	persons, err := repo.Search(ctx, SearchParams{Name: &input.Name})
	if err != nil {
		t.Fatalf("search persons: %v", err)
	}

	for _, person := range persons {
		if person.ID == id {
			t.Error("soft-deleted person appeared in search results")
		}
	}
}

func TestRepositoryDeleteAlreadyDeletedPerson(t *testing.T) {
	pool := newIntegrationPool(t)
	ctx := context.Background()
	repo := NewRepository(pool)

	input := Person{
		Name:    fmt.Sprintf("Repeat%d", time.Now().UnixNano()%1_000_000_000),
		Surname: "IntegrationTest",
	}

	id, err := repo.Add(ctx, input)
	if err != nil {
		t.Fatalf("add person: %v", err)
	}

	t.Cleanup(func() {
		_, err := pool.Exec(ctx, `DELETE FROM persons WHERE id = $1`, id)
		if err != nil {
			t.Errorf("clean up test person: %v", err)
		}
	})

	err = repo.Delete(ctx, id)
	if err != nil {
		t.Fatalf("first delete: %v", err)
	}

	err = repo.Delete(ctx, id)
	if err == nil {
		t.Fatal("an already deleted person was deleted")
	}
}