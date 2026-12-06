package driver

import (
	cu "github.com/nervatura/component/pkg/util"
	md "github.com/nervatura/nervatura/v6/pkg/model"
)

// DataDriver a general datastore interface
type DataDriver interface {
	Properties() struct {
		SQL, Transaction bool
	} //DataDriver features
	Connection() struct {
		Alias     string
		Connected bool
		Engine    string
	} //Returns the database connection
	SetConfig(conf cu.IM)                                                      //Sets the configuration for the driver
	CreateConnection(string, string) error                                     //Create a new database connection
	CloseConnection() error                                                    //Create a IESF Database
	Query(queries []md.Query, transaction any) ([]cu.IM, error)                //Query is a basic nosql friendly queries the database
	QuerySQL(sqlString string, params []any, transaction any) ([]cu.IM, error) //Executes a SQL query
	Update(options md.Update) (int64, error)                                   //Update is a basic nosql friendly update/insert/delete and returns the update/insert id
	UpdateSQL(sqlString string, transaction any) error                         //Executes a SQL query string
	BeginTransaction() (any, error)                                            //Begins a transaction and returns an it
	CommitTransaction(trans any) error                                         //Commit a transaction
	RollbackTransaction(trans any) error                                       //Rollback a transaction
}

// Drivers -> linked database drivers by engine type
var Drivers map[string]string

func registerDriver(driver, engine string) {
	// Only one driver per engine type is stored.
	if Drivers == nil {
		Drivers = make(map[string]string)
	}
	if driver != "" {
		Drivers[engine] = driver
	}
}

func GetDrivers() []string {
	var drivers []string
	for driver := range Drivers {
		drivers = append(drivers, driver)
	}
	return drivers
}
