package database

import (
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/samber/lo"
)

func GenerateInsertQuery(tablename string, values map[string]interface{}) (string, pgx.StrictNamedArgs) {
	query := `INSERT INTO ` + tablename

	mapKeys := lo.Keys(values)

	namedArgs := lo.Map(mapKeys, func(elem string, index int) string {
		return "@" + elem
	})

	keys := strings.Join(mapKeys, ", ")
	argKeys := strings.Join(namedArgs, ", ")
	query = fmt.Sprintf("%s (%s) VALUES (%s) RETURNING name, created_at, udpated_at", query, keys, argKeys)

	args := pgx.StrictNamedArgs(values)

	return query, args
}

func GenerateGetQuery(tablename string, values map[string]interface{}) {

}
