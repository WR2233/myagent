package main

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"

	"github.com/yourorg/kakeibo/internal/domain/repository"
	"github.com/yourorg/kakeibo/internal/infrastructure/persistence/inmemory"
	supabaseinfra "github.com/yourorg/kakeibo/internal/infrastructure/persistence/supabase"
	"github.com/yourorg/kakeibo/internal/presentation/handler"
	"github.com/yourorg/kakeibo/internal/presentation/router"
	expenseusecase "github.com/yourorg/kakeibo/internal/usecase/expense"
	"github.com/yourorg/kakeibo/pkg/clock"
)

func main() {
	useInMemory := os.Getenv("USE_INMEMORY") == "true"

	var db *sql.DB
	if !useInMemory {
		var err error
		dbURL := os.Getenv("DATABASE_URL")
		if dbURL == "" {
			log.Fatalf("DATABASE_URL environment variable not set")
		}

		db, err = sql.Open("postgres", dbURL)
		if err != nil {
			log.Fatalf("failed to open DB: %v", err)
		}
		defer db.Close()

		if err := db.Ping(); err != nil {
			log.Fatalf("failed to ping DB: %v", err)
		}
	}

	var expenseRepo repository.ExpenseRepository

	if useInMemory {
		expenseRepo = inmemory.NewInMemoryExpenseRepository()
	} else {
		expenseRepo = supabaseinfra.NewSupabaseExpenseRepository(db)
	}

	clk := clock.NewRealClock()

	expenseUC := expenseusecase.NewExpenseUsecase(expenseRepo, clk)

	expenseHandler := handler.NewExpenseHandler(expenseUC)

	e := router.New(expenseHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("starting server on :%s", port)
	e.Logger.Fatal(e.Start(":" + port))
}
