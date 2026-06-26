package circles

import (
	"context"
	"database/sql"
	"log"

	"github.com/google/uuid"
	database "github.com/micaroni/habit-butler/db"
	"github.com/micaroni/habit-butler/internal/literals"
)

var ctx context.Context
var db *sql.DB

func CreateCircle(tablename string, owner string) error {
	args := map[string]interface{}{
		"circle_id":  uuid.New(),
		"created_by": owner,
	}

	query, queryArgs := database.GenerateInsertQuery(literals.TableCircles, args)

	result, err := db.ExecContext(ctx, query, queryArgs)
	if err != nil {
		log.Fatal(err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		log.Fatal(err)
	}
	if rows != 1 {
		log.Fatalf("expected to affect 1 row, affected %d", rows)
	}

	return err
}
