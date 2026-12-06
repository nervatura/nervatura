//go:build postgres || all
// +build postgres all

package driver

//import _ "github.com/lib/pq" // postgres driver
import _ "github.com/jackc/pgx/v5/stdlib"

func init() {
	registerDriver("pgx", "postgres")
}
