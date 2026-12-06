//go:build mysql || all
// +build mysql all

package driver

import _ "github.com/go-sql-driver/mysql" // mysql driver

func init() {
	registerDriver("mysql", "mysql")
}
