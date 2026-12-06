package driver

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"reflect"
	"testing"

	cu "github.com/nervatura/component/pkg/util"
	md "github.com/nervatura/nervatura/v6/pkg/model"
	_ "github.com/nervatura/nervatura/v6/test/sqltest"
)

func TestSQLDriver_Properties(t *testing.T) {
	type fields struct {
		alias   string
		connStr string
		engine  string
		Db      *sql.DB
		closed  bool
		Config  cu.IM
	}
	tests := []struct {
		name   string
		fields fields
		want   struct{ SQL, Transaction bool }
	}{
		{
			name:   "call",
			fields: fields{},
			want:   struct{ SQL, Transaction bool }{SQL: true, Transaction: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ds := &SQLDriver{
				alias:   tt.fields.alias,
				connStr: tt.fields.connStr,
				engine:  tt.fields.engine,
				Db:      tt.fields.Db,
				closed:  tt.fields.closed,
				Config:  tt.fields.Config,
			}
			if got := ds.Properties(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SQLDriver.Properties() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSQLDriver_Connection(t *testing.T) {
	type fields struct {
		alias   string
		connStr string
		engine  string
		Db      *sql.DB
		closed  bool
		Config  cu.IM
	}
	tests := []struct {
		name   string
		fields fields
		want   struct {
			Alias     string
			Connected bool
			Engine    string
		}
	}{
		{
			name: "call",
			fields: fields{
				engine: "postgres",
				Db:     nil,
				alias:  "test",
			},
			want: struct {
				Alias     string
				Connected bool
				Engine    string
			}{
				Alias:     "test",
				Connected: false,
				Engine:    "postgres",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ds := &SQLDriver{
				alias:   tt.fields.alias,
				connStr: tt.fields.connStr,
				engine:  tt.fields.engine,
				Db:      tt.fields.Db,
				closed:  tt.fields.closed,
				Config:  tt.fields.Config,
			}
			if got := ds.Connection(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SQLDriver.Connection() = %v, want %v", got, tt.want)
			}
		})
	}
}

type errorDriver struct{}

func (d errorDriver) Open(name string) (driver.Conn, error) {
	return &errorConn{}, nil
}

type errorConn struct{}

func (c *errorConn) Prepare(query string) (driver.Stmt, error) { return nil, nil }
func (c *errorConn) Close() error {
	return errors.New("forced close error")
}
func (c *errorConn) Begin() (driver.Tx, error) { return nil, nil }

func init() {
	sql.Register("error", errorDriver{})
	sql.Register("sqlcover", sqlCoverDriver{})
}

type sqlCoverDriver struct{}

func (sqlCoverDriver) Open(name string) (driver.Conn, error) {
	return &sqlCoverConn{mode: name}, nil
}

type sqlCoverConn struct {
	mode string
}

func (c *sqlCoverConn) Prepare(query string) (driver.Stmt, error) {
	return &sqlCoverStmt{conn: c}, nil
}

func (c *sqlCoverConn) Close() error { return nil }

func (c *sqlCoverConn) Begin() (driver.Tx, error) { return sqlCoverTx{}, nil }

func (c *sqlCoverConn) Ping(context.Context) error {
	if c.mode == "ping_error" {
		return errors.New("ping failed")
	}
	return nil
}

func (c *sqlCoverConn) QueryContext(_ context.Context, _ string, _ []driver.NamedValue) (driver.Rows, error) {
	if c.mode == "query_error" {
		return nil, errors.New("query failed")
	}
	if c.mode == "no_rows" {
		return &sqlCoverRows{}, nil
	}
	return &sqlCoverRows{values: [][]driver.Value{{int64(42)}}}, nil
}

func (c *sqlCoverConn) ExecContext(_ context.Context, _ string, _ []driver.NamedValue) (driver.Result, error) {
	if c.mode == "exec_error" {
		return nil, errors.New("exec failed")
	}
	if c.mode == "rows_affected_error" {
		return sqlCoverResult{rowsAffectedErr: errors.New("rows affected failed")}, nil
	}
	return sqlCoverResult{lastInsertID: 7, rowsAffected: 1}, nil
}

type sqlCoverStmt struct {
	conn *sqlCoverConn
}

func (s *sqlCoverStmt) Close() error  { return nil }
func (s *sqlCoverStmt) NumInput() int { return -1 }
func (s *sqlCoverStmt) Exec([]driver.Value) (driver.Result, error) {
	return s.conn.ExecContext(context.Background(), "", nil)
}
func (s *sqlCoverStmt) Query([]driver.Value) (driver.Rows, error) {
	return s.conn.QueryContext(context.Background(), "", nil)
}

type sqlCoverTx struct{}

func (sqlCoverTx) Commit() error   { return nil }
func (sqlCoverTx) Rollback() error { return nil }

type sqlCoverRows struct {
	values [][]driver.Value
	index  int
}

func (r *sqlCoverRows) Columns() []string { return []string{"id"} }
func (r *sqlCoverRows) Close() error      { return nil }
func (r *sqlCoverRows) Next(values []driver.Value) error {
	if r.index >= len(r.values) {
		return io.EOF
	}
	copy(values, r.values[r.index])
	r.index++
	return nil
}

type sqlCoverResult struct {
	lastInsertID    int64
	rowsAffected    int64
	rowsAffectedErr error
}

func (r sqlCoverResult) LastInsertId() (int64, error) { return r.lastInsertID, nil }
func (r sqlCoverResult) RowsAffected() (int64, error) {
	return r.rowsAffected, r.rowsAffectedErr
}

func TestSQLDriver_CreateConnection(t *testing.T) {
	type fields struct {
		alias   string
		connStr string
		engine  string
		Db      *sql.DB
		closed  bool
		Config  cu.IM
	}
	type args struct {
		alias   string
		connStr string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name: "db_close_error",
			fields: fields{
				Db: func() *sql.DB {
					db, _ := sql.Open("sqltest", "close_error")
					db.Ping()
					return db
				}(),
			},
			args: args{
				alias:   "test",
				connStr: "sqltest://:memory:",
			},
			wantErr: true,
		},
		{
			name: "sqlite_pragma",
			fields: fields{
				Db: func() *sql.DB {
					db, _ := sql.Open("sqltest", "test")
					return db
				}(),
			},
			args: args{
				alias:   "test",
				connStr: "sqltest://test",
			},
			wantErr: false,
		},
		{
			name:   "mysql",
			fields: fields{},
			args: args{
				alias:   "test",
				connStr: "mysql://test:test@tcp(localhost:1234)/aisolar?value=1",
			},
			wantErr: true,
		},
		{
			name:   "mysql",
			fields: fields{},
			args: args{
				alias:   "test",
				connStr: "mysql://",
			},
			wantErr: true,
		},
		{
			name:   "postgres",
			fields: fields{},
			args: args{
				alias:   "test",
				connStr: "postgres://test:test@tcp(localhost:1234)/aisolar?value=1",
			},
			wantErr: true,
		},
		{
			name:   "invalid_dbs_types",
			fields: fields{},
			args: args{
				alias:   "test",
				connStr: "invalid://test:test@tcp(localhost:1234)/aisolar",
			},
			wantErr: true,
		},
		{
			name:   "mssql",
			fields: fields{},
			args: args{
				alias:   "test",
				connStr: "mssql://sa:Password1234_1@localhost:1433?database=aisolar",
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ds := &SQLDriver{
				alias:   tt.fields.alias,
				connStr: tt.fields.connStr,
				engine:  tt.fields.engine,
				Db:      tt.fields.Db,
				closed:  tt.fields.closed,
				Config:  tt.fields.Config,
			}
			if err := ds.CreateConnection(tt.args.alias, tt.args.connStr); (err != nil) != tt.wantErr {
				t.Errorf("SQLDriver.CreateConnection() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSQLDriver_CloseConnection(t *testing.T) {
	type fields struct {
		alias   string
		connStr string
		engine  string
		Db      *sql.DB
		closed  bool
		Config  cu.IM
	}
	tests := []struct {
		name    string
		fields  fields
		wantErr bool
	}{
		{
			name: "close",
			fields: fields{
				Db: nil,
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ds := &SQLDriver{
				alias:   tt.fields.alias,
				connStr: tt.fields.connStr,
				engine:  tt.fields.engine,
				Db:      tt.fields.Db,
				closed:  tt.fields.closed,
				Config:  tt.fields.Config,
			}
			if err := ds.CloseConnection(); (err != nil) != tt.wantErr {
				t.Errorf("SQLDriver.CloseConnection() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSQLDriver_checkConnection(t *testing.T) {
	type fields struct {
		alias   string
		connStr string
		engine  string
		Db      *sql.DB
		closed  bool
		Config  cu.IM
	}
	tests := []struct {
		name   string
		fields fields
	}{
		{
			name: "reconnect",
			fields: fields{
				closed:  true,
				alias:   "test",
				connStr: "test://test:test@tcp(localhost:1234)/aisolar",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ds := &SQLDriver{
				alias:   tt.fields.alias,
				connStr: tt.fields.connStr,
				engine:  tt.fields.engine,
				Db:      tt.fields.Db,
				closed:  tt.fields.closed,
				Config:  tt.fields.Config,
			}
			ds.checkConnection()
		})
	}
}

func TestSQLDriver_getPrmString(t *testing.T) {
	type fields struct {
		alias   string
		connStr string
		engine  string
		Db      *sql.DB
		closed  bool
		Config  cu.IM
	}
	type args struct {
		index int
	}
	tests := []struct {
		name   string
		fields fields
		args   args
		want   string
	}{
		{
			name: "postgres",
			fields: fields{
				engine: "postgres",
			},
			args: args{
				index: 1,
			},
			want: "$1",
		},
		{
			name: "sqlite",
			fields: fields{
				engine: "sqlite",
			},
			args: args{
				index: 1,
			},
			want: "?",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ds := &SQLDriver{
				alias:   tt.fields.alias,
				connStr: tt.fields.connStr,
				engine:  tt.fields.engine,
				Db:      tt.fields.Db,
				closed:  tt.fields.closed,
				Config:  tt.fields.Config,
			}
			if got := ds.getPrmString(tt.args.index); got != tt.want {
				t.Errorf("SQLDriver.getPrmString() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSQLDriver_getFilterString(t *testing.T) {
	type fields struct {
		alias   string
		connStr string
		engine  string
		Db      *sql.DB
		closed  bool
		Config  cu.IM
	}
	type args struct {
		filter    md.Filter
		start     bool
		sqlString string
		params    []any
		prmIndex  int
	}
	tests := []struct {
		name   string
		fields fields
		args   args
		want   string
		want1  []any
	}{
		{
			name:   "start_eq",
			fields: fields{},
			args: args{
				start:     true,
				sqlString: "",
				params:    []any{},
				filter: md.Filter{
					Field: "fieldname",
					Comp:  "==",
					Value: "value",
				},
			},
			want:  "(fieldname=?)",
			want1: []any{"value"},
		},
		{
			name:   "and_like",
			fields: fields{},
			args: args{
				sqlString: "",
				params:    []any{},
				filter: md.Filter{
					Or:    false,
					Field: "fieldname",
					Comp:  "like",
					Value: "value",
				},
			},
			want:  " and (fieldname like ?)",
			want1: []any{"value"},
		},
		{
			name:   "or_is",
			fields: fields{},
			args: args{
				sqlString: "",
				params:    []any{},
				filter: md.Filter{
					BlockStart: true,
					BlockEnd:   true,
					Or:         true,
					Field:      "fieldname",
					Comp:       "is",
					Value:      "null",
				},
			},
			want:  " or ((fieldname is null))",
			want1: []any{},
		},
		{
			name:   "and_in",
			fields: fields{},
			args: args{
				sqlString: "",
				params:    []any{},
				filter: md.Filter{
					Or:    false,
					Field: "fieldname",
					Comp:  "in",
					Value: "value1,value2,value3",
				},
			},
			want:  " and (fieldname in(?,?,?))",
			want1: []any{"value1", "value2", "value3"},
		},
		{
			name:   "and_in_query",
			fields: fields{},
			args: args{
				sqlString: "",
				params:    []any{},
				filter: md.Filter{
					Field: "fieldname",
					Comp:  "in",
					Value: md.Query{
						Fields: []string{"field1", "field2"},
						From:   "table",
						Filters: []md.Filter{
							{
								Field: "field1",
								Comp:  "==",
								Value: "value",
							},
						},
					},
				},
			},
			want:  " and (fieldname in(select field1,field2 from table where (field1=?)))",
			want1: []any{"value"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ds := &SQLDriver{
				alias:   tt.fields.alias,
				connStr: tt.fields.connStr,
				engine:  tt.fields.engine,
				Db:      tt.fields.Db,
				closed:  tt.fields.closed,
				Config:  tt.fields.Config,
			}
			got, got1 := ds.getFilterString(tt.args.filter, tt.args.start, tt.args.sqlString, tt.args.params, tt.args.prmIndex)
			if got != tt.want {
				t.Errorf("SQLDriver.getFilterString() got = %v, want %v", got, tt.want)
			}
			if !reflect.DeepEqual(got1, tt.want1) {
				t.Errorf("SQLDriver.getFilterString() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestSQLDriver_decodeSQL(t *testing.T) {
	type fields struct {
		alias   string
		connStr string
		engine  string
		Db      *sql.DB
		closed  bool
		Config  cu.IM
	}
	type args struct {
		queries  []md.Query
		prmIndex int
	}
	tests := []struct {
		name   string
		fields fields
		args   args
		want   string
		want1  []any
		engine string
	}{
		{
			name:   "queries",
			fields: fields{},
			engine: "sqlite",
			args: args{
				queries: []md.Query{
					{
						Fields: []string{"field1", "field2"},
						From:   "table",
						Filters: []md.Filter{
							{
								Field: "field1",
								Comp:  "==",
								Value: "value",
							},
							{
								Or:    false,
								Field: "field2",
								Comp:  "in",
								Value: "1,2,3",
							},
						},
						OrderBy: []string{"field1"},
					},
					{
						Fields: []string{"field1", "field2"},
						From:   "table",
						Filters: []md.Filter{
							{
								Field: "field1",
								Comp:  "==",
								Value: "value",
							},
							{
								Or:    false,
								Field: "field2",
								Comp:  "in",
								Value: "1,2,3",
							},
						},
						OrderBy: []string{"field1"},
						Limit:   10,
						Offset:  5,
					},
				},
			},
			want:  "select field1,field2 from table where (field1=?) and (field2 in(?,?,?)) order by field1 union select field1,field2 from table where (field1=?) and (field2 in(?,?,?)) order by field1 limit 10 offset 5",
			want1: []any{"value", "1", "2", "3", "value", "1", "2", "3"},
		},
		{
			name:   "queries_mssql",
			fields: fields{},
			engine: "mssql",
			args: args{
				queries: []md.Query{
					{
						Fields: []string{"field1", "field2"},
						From:   "table",
						Filters: []md.Filter{
							{
								Field: "field1",
								Comp:  "==",
								Value: "value",
							},
							{
								Or:    false,
								Field: "field2",
								Comp:  "in",
								Value: "1,2,3",
							},
						},
						OrderBy: []string{"field1"},
					},
					{
						Fields: []string{"field1", "field2"},
						From:   "table",
						Filters: []md.Filter{
							{
								Field: "field1",
								Comp:  "==",
								Value: "value",
							},
							{
								Or:    false,
								Field: "field2",
								Comp:  "in",
								Value: "1,2,3",
							},
						},
						OrderBy: []string{"field1"},
						Limit:   10,
						Offset:  5,
					},
				},
			},
			want:  "select top(10) field1,field2 from table where (field1=?) and (field2 in(?,?,?)) order by field1 union select top(10) field1,field2 from table where (field1=?) and (field2 in(?,?,?)) order by field1 offset 5",
			want1: []any{"value", "1", "2", "3", "value", "1", "2", "3"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ds := &SQLDriver{
				alias:   tt.fields.alias,
				connStr: tt.fields.connStr,
				engine:  tt.engine,
				Db:      tt.fields.Db,
				closed:  tt.fields.closed,
				Config:  tt.fields.Config,
			}
			got, got1 := ds.decodeSQL(tt.args.queries, tt.args.prmIndex)
			if got != tt.want {
				t.Errorf("SQLDriver.decodeSQL() got = %v, want %v", got, tt.want)
			}
			if !reflect.DeepEqual(got1, tt.want1) {
				t.Errorf("SQLDriver.decodeSQL() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestSQLDriver_Query(t *testing.T) {
	type fields struct {
		alias   string
		connStr string
		engine  string
		Db      *sql.DB
		closed  bool
		Config  cu.IM
	}
	type args struct {
		queries []md.Query
		trans   any
	}
	db, _ := sql.Open("sqltest", "query_error")
	trans, _ := db.Begin()
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name: "query",
			fields: fields{
				engine: "sqltest",
				Db:     db,
			},
			args: args{
				queries: []md.Query{
					{
						Fields: []string{"field1", "field2"},
						From:   "table",
						Filters: []md.Filter{
							{
								Field: "field1",
								Comp:  "==",
								Value: "value",
							},
							{
								Or:    false,
								Field: "field2",
								Comp:  "in",
								Value: "1,2,3",
							},
						},
						OrderBy: []string{"field1"},
					},
				},
				trans: trans,
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ds := &SQLDriver{
				alias:   tt.fields.alias,
				connStr: tt.fields.connStr,
				engine:  tt.fields.engine,
				Db:      tt.fields.Db,
				closed:  tt.fields.closed,
				Config:  tt.fields.Config,
			}
			_, err := ds.Query(tt.args.queries, tt.args.trans)
			if (err != nil) != tt.wantErr {
				t.Errorf("SQLDriver.Query() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
		})
	}
}

func TestSQLDriver_QuerySQL(t *testing.T) {
	type fields struct {
		alias   string
		connStr string
		engine  string
		Db      *sql.DB
		closed  bool
		Config  cu.IM
	}
	type args struct {
		sqlString string
		params    []any
		trans     any
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name: "query",
			fields: fields{
				engine: "postgres",
				Db: func() *sql.DB {
					db, _ := sql.Open("sqltest", "test")
					return db
				}(),
			},
			args: args{
				sqlString: "select *, 3 as count from test where id=? and name=?",
				params:    []any{"1", "test"},
			},
			wantErr: false,
		},
		{
			name: "too many parameters",
			fields: fields{
				engine: "postgres",
				Db: func() *sql.DB {
					db, _ := sql.Open("sqltest", "test")
					return db
				}(),
			},
			args: args{
				sqlString: "select *, 3 as count from test where id=? and name=? and id=?",
				params:    []any{"1", "test"},
			},
			wantErr: true,
		},
		{
			name: "invalid_trans",
			args: args{
				sqlString: "",
				params:    []any{},
				trans:     "trans",
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ds := &SQLDriver{
				alias:   tt.fields.alias,
				connStr: tt.fields.connStr,
				engine:  tt.fields.engine,
				Db:      tt.fields.Db,
				closed:  tt.fields.closed,
				Config:  tt.fields.Config,
			}
			_, err := ds.QuerySQL(tt.args.sqlString, tt.args.params, tt.args.trans)
			if (err != nil) != tt.wantErr {
				t.Errorf("SQLDriver.QuerySQL() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
		})
	}
}

type testResult struct {
}

func (tr testResult) LastInsertId() (int64, error) {
	return 0, errors.New("error")
}

func (tr testResult) RowsAffected() (int64, error) {
	return 0, nil
}

func TestSQLDriver_lastInsertID(t *testing.T) {
	type fields struct {
		alias   string
		connStr string
		engine  string
		Db      *sql.DB
		closed  bool
		Config  cu.IM
	}
	type args struct {
		model  string
		result sql.Result
		trans  any
	}
	db, _ := sql.Open("sqltest", "test")
	trans, _ := db.Begin()
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name: "postgres",
			fields: fields{
				engine: "postgres",
				Db:     db,
			},
			args: args{
				model:  "table",
				result: testResult{},
				trans:  trans,
			},
			wantErr: true,
		},
		{
			name: "mssql",
			fields: fields{
				engine: "mssql",
				Db:     db,
			},
			args: args{
				model:  "table",
				result: testResult{},
			},
			wantErr: true,
		},
		{
			name: "mysql",
			fields: fields{
				engine: "mysql",
				Db:     db,
			},
			args: args{
				model:  "table",
				result: testResult{},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ds := &SQLDriver{
				alias:   tt.fields.alias,
				connStr: tt.fields.connStr,
				engine:  tt.fields.engine,
				Db:      tt.fields.Db,
				closed:  tt.fields.closed,
				Config:  tt.fields.Config,
			}
			_, err := ds.lastInsertID(tt.args.model, tt.args.result, tt.args.trans)
			if (err != nil) != tt.wantErr {
				t.Errorf("SQLDriver.lastInsertID() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
		})
	}
}

func TestSQLDriver_Update(t *testing.T) {
	type fields struct {
		alias   string
		connStr string
		engine  string
		Db      *sql.DB
		closed  bool
		Config  cu.IM
	}
	type args struct {
		options md.Update
	}
	db, _ := sql.Open("sqltest", "test")
	trans, _ := db.Begin()
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name: "insert",
			fields: fields{
				engine: "sqlite",
				Db:     db,
			},
			args: args{
				options: md.Update{
					Model: "test",
					IDKey: int64(0),
					Values: cu.IM{
						"value": "insert",
					},
					Trans: func() any {
						db, _ := sql.Open("sqltest", "rows_affected")
						trans, _ := db.Begin()
						return trans
					}(),
				},
			},
			wantErr: false,
		},
		{
			name: "update",
			fields: fields{
				engine: "sqlite",
				Db:     db,
			},
			args: args{
				options: md.Update{
					Model: "test",
					IDKey: int64(1),
					Values: cu.IM{
						"value": "update",
					},
					Trans: func() any {
						db, _ := sql.Open("sqltest", "rows_affected")
						trans, _ := db.Begin()
						return trans
					}(),
				},
			},
			wantErr: false,
		},
		{
			name: "update",
			fields: fields{
				engine: "sqlite",
				Db:     db,
			},
			args: args{
				options: md.Update{
					Model: "test",
					IDKey: int64(5),
					Values: cu.IM{
						"value": "update",
					},
					Trans: trans,
				},
			},
			wantErr: false,
		},
		{
			name: "delete",
			fields: fields{
				engine: "sqlite",
				Db: func() *sql.DB {
					db, _ := sql.Open("sqltest", "exec_error")
					return db
				}(),
			},
			args: args{
				options: md.Update{
					Model:  "test2",
					IDKey:  int64(1),
					Values: cu.IM{},
				},
			},
			wantErr: true,
		},
		{
			name: "invalid_trans",
			fields: fields{
				engine: "sqlite",
				Db:     db,
			},
			args: args{
				options: md.Update{
					Model:  "test2",
					IDKey:  int64(1),
					Values: cu.IM{},
					Trans:  "trans",
				},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ds := &SQLDriver{
				alias:   tt.fields.alias,
				connStr: tt.fields.connStr,
				engine:  tt.fields.engine,
				Db:      tt.fields.Db,
				closed:  tt.fields.closed,
				Config:  tt.fields.Config,
			}
			_, err := ds.Update(tt.args.options)
			if (err != nil) != tt.wantErr {
				t.Errorf("SQLDriver.Update() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
		})
	}
}

func TestSQLDriver_BeginTransaction(t *testing.T) {
	type fields struct {
		alias   string
		connStr string
		engine  string
		Db      *sql.DB
		closed  bool
		Config  cu.IM
	}
	tests := []struct {
		name    string
		fields  fields
		wantErr bool
	}{
		{
			name: "begin",
			fields: fields{
				Db: func() *sql.DB {
					db, _ := sql.Open("sqltest", "test")
					return db
				}(),
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ds := &SQLDriver{
				alias:   tt.fields.alias,
				connStr: tt.fields.connStr,
				engine:  tt.fields.engine,
				Db:      tt.fields.Db,
				closed:  tt.fields.closed,
				Config:  tt.fields.Config,
			}
			_, err := ds.BeginTransaction()
			if (err != nil) != tt.wantErr {
				t.Errorf("SQLDriver.BeginTransaction() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
		})
	}
}

func TestSQLDriver_CommitTransaction(t *testing.T) {
	type fields struct {
		alias   string
		connStr string
		engine  string
		Db      *sql.DB
		closed  bool
		Config  cu.IM
	}
	type args struct {
		trans any
	}
	db, _ := sql.Open("sqltest", "test")
	trans, _ := db.Begin()
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name: "commit_ok",
			fields: fields{
				Db: db,
			},
			args: args{
				trans: trans,
			},
			wantErr: false,
		},
		{
			name: "invalid_trans",
			fields: fields{
				Db: db,
			},
			args: args{
				trans: "trans",
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ds := &SQLDriver{
				alias:   tt.fields.alias,
				connStr: tt.fields.connStr,
				engine:  tt.fields.engine,
				Db:      tt.fields.Db,
				closed:  tt.fields.closed,
				Config:  tt.fields.Config,
			}
			if err := ds.CommitTransaction(tt.args.trans); (err != nil) != tt.wantErr {
				t.Errorf("SQLDriver.CommitTransaction() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSQLDriver_RollbackTransaction(t *testing.T) {
	type fields struct {
		alias   string
		connStr string
		engine  string
		Db      *sql.DB
		closed  bool
		Config  cu.IM
	}
	type args struct {
		trans any
	}
	db, _ := sql.Open("sqltest", "test")
	trans, _ := db.Begin()
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name: "rb_ok",
			fields: fields{
				Db: db,
			},
			args: args{
				trans: trans,
			},
			wantErr: false,
		},
		{
			name: "invalid_trans",
			fields: fields{
				Db: db,
			},
			args: args{
				trans: "trans",
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ds := &SQLDriver{
				alias:   tt.fields.alias,
				connStr: tt.fields.connStr,
				engine:  tt.fields.engine,
				Db:      tt.fields.Db,
				closed:  tt.fields.closed,
				Config:  tt.fields.Config,
			}
			if err := ds.RollbackTransaction(tt.args.trans); (err != nil) != tt.wantErr {
				t.Errorf("SQLDriver.RollbackTransaction() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSQLDriver_UpdateSQL(t *testing.T) {
	type fields struct {
		alias   string
		connStr string
		engine  string
		Db      *sql.DB
		closed  bool
		Config  cu.IM
	}
	type args struct {
		sqlString   string
		transaction any
	}
	db, _ := sql.Open("sqltest", "test")
	trans, _ := db.Begin()
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name: "update trans",
			fields: fields{
				engine: "sqlite",
				Db:     db,
			},
			args: args{
				sqlString:   "update test set value = 'update' where id = 1",
				transaction: trans,
			},
			wantErr: false,
		},
		{
			name: "update",
			fields: fields{
				engine: "sqlite",
				Db:     db,
			},
			args: args{
				sqlString:   "update test set value = 'update' where id = 1",
				transaction: nil,
			},
			wantErr: false,
		},
		{
			name: "invalid_trans",
			fields: fields{
				engine: "sqlite",
				Db:     db,
			},
			args: args{
				sqlString:   "update test set value = 'update' where id = 1",
				transaction: "trans",
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ds := &SQLDriver{
				alias:   tt.fields.alias,
				connStr: tt.fields.connStr,
				engine:  tt.fields.engine,
				Db:      tt.fields.Db,
				closed:  tt.fields.closed,
				Config:  tt.fields.Config,
			}
			if err := ds.UpdateSQL(tt.args.sqlString, tt.args.transaction); (err != nil) != tt.wantErr {
				t.Errorf("SQLDriver.UpdateSQL() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSQLDriver_CreateConnectionPoolReuse(t *testing.T) {
	const connStr = "postgres://sqlcover-pool-reuse"
	db, err := sql.Open("sqlcover", "ok")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	pools.Store(connStr, db)
	defer pools.Delete(connStr)

	ds := &SQLDriver{Db: db, shared: true}
	if err := ds.CreateConnection("reused", connStr); err != nil {
		t.Fatalf("CreateConnection() error = %v", err)
	}
	if ds.Db != db || !ds.shared || ds.alias != "reused" {
		t.Errorf("pool reuse state = %#v, want the stored shared pool", ds)
	}
	if err := ds.CloseConnection(); err != nil {
		t.Errorf("CloseConnection() for shared pool error = %v", err)
	}
	if err := db.Ping(); err != nil {
		t.Errorf("shared pool was closed: %v", err)
	}
}

func TestSQLDriver_CreateConnectionPostgresPool(t *testing.T) {
	const connStr = "postgres://sqlcover-pool-create"
	pools.Delete(connStr)
	defer pools.Delete(connStr)

	ready := make(chan *sql.DB, 2)
	release := make(chan struct{})
	openDB := func(_, _ string) (*sql.DB, error) {
		db, err := sql.Open("sqlcover", "ok")
		if err != nil {
			return nil, err
		}
		ready <- db
		<-release
		return db, nil
	}
	first := &SQLDriver{openDB: openDB}
	second := &SQLDriver{openDB: openDB}
	results := make(chan error, 2)
	go func() { results <- first.CreateConnection("first", connStr) }()
	go func() { results <- second.CreateConnection("second", connStr) }()

	opened := []*sql.DB{<-ready, <-ready}
	close(release)
	for range 2 {
		if err := <-results; err != nil {
			t.Fatalf("CreateConnection() error = %v", err)
		}
	}

	pool, ok := pools.Load(connStr)
	if !ok {
		t.Fatal("PostgreSQL connection pool was not stored")
	}
	sharedDB := pool.(*sql.DB)
	defer sharedDB.Close()
	for _, ds := range []*SQLDriver{first, second} {
		if ds.Db != sharedDB || !ds.shared {
			t.Errorf("driver did not share the pool: Db=%p shared=%v", ds.Db, ds.shared)
		}
	}
	for _, db := range opened {
		if db != sharedDB {
			_ = db.Close()
		}
	}
}

func TestSQLDriver_CreateConnectionPingError(t *testing.T) {
	var opened *sql.DB
	ds := &SQLDriver{
		openDB: func(_, _ string) (*sql.DB, error) {
			var err error
			opened, err = sql.Open("sqlcover", "ping_error")
			return opened, err
		},
	}
	if err := ds.CreateConnection("ping", "postgres://sqlcover-ping-error"); err == nil {
		t.Fatal("CreateConnection() error = nil, want ping error")
	}
	if opened != nil {
		_ = opened.Close()
	}
}

func TestSQLDriver_CloseConnectionStates(t *testing.T) {
	t.Run("closes owned connection", func(t *testing.T) {
		db, err := sql.Open("sqlcover", "ok")
		if err != nil {
			t.Fatal(err)
		}
		ds := &SQLDriver{Db: db, connStr: "postgres://owned"}
		if err := ds.CloseConnection(); err != nil {
			t.Fatalf("CloseConnection() error = %v", err)
		}
		if !ds.closed {
			t.Error("owned connection was not marked closed")
		}
	})

	t.Run("keeps in-memory connection open", func(t *testing.T) {
		db, err := sql.Open("sqlcover", "ok")
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		ds := &SQLDriver{Db: db, connStr: "sqlite://:memory:"}
		if err := ds.CloseConnection(); err != nil {
			t.Fatalf("CloseConnection() error = %v", err)
		}
		if ds.closed {
			t.Error("in-memory connection was marked closed")
		}
		if err := db.Ping(); err != nil {
			t.Errorf("in-memory connection was closed: %v", err)
		}
	})

	t.Run("does not close twice", func(t *testing.T) {
		db, err := sql.Open("sqlcover", "ok")
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		ds := &SQLDriver{Db: db, connStr: "postgres://already-closed", closed: true}
		if err := ds.CloseConnection(); err != nil {
			t.Fatalf("CloseConnection() error = %v", err)
		}
		if err := db.Ping(); err != nil {
			t.Errorf("already-closed branch closed the connection: %v", err)
		}
	})
}

func TestSQLDriver_lastInsertIDMSSQLTransaction(t *testing.T) {
	db, err := sql.Open("sqlcover", "ok")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	trans, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer trans.Rollback()

	ds := &SQLDriver{engine: "mssql", Db: db}
	got, err := ds.lastInsertID("test", testResult{}, trans)
	if err != nil || got != 42 {
		t.Errorf("lastInsertID() = %d, %v; want 42, nil", got, err)
	}
}

func TestSQLDriver_UpdatePostgresAndRowsAffectedError(t *testing.T) {
	t.Run("postgres insert returning id", func(t *testing.T) {
		db, err := sql.Open("sqlcover", "ok")
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		ds := &SQLDriver{engine: "postgres", Db: db, connStr: "postgres://update-test"}
		got, err := ds.Update(md.Update{Model: "test", Values: cu.IM{"value": "insert"}})
		if err != nil || got != 7 {
			t.Errorf("Update() = %d, %v; want 42, nil", got, err)
		}
	})

	t.Run("rows affected error", func(t *testing.T) {
		db, err := sql.Open("sqlcover", "rows_affected_error")
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		ds := &SQLDriver{engine: "sqlite", Db: db}
		if _, err := ds.Update(md.Update{Model: "test", IDKey: 1, Values: cu.IM{"value": "update"}}); err == nil {
			t.Fatal("Update() error = nil, want RowsAffected error")
		}
	})
}

func TestSQLDriver_CreateConnectionPostgresLoadOrStore(t *testing.T) {
	t.Run("postgres load or store new", func(t *testing.T) {
		db, err := sql.Open("sqltest", "ok")
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()

		// Register sqltest as postgres driver for this test
		oldDrivers := Drivers
		defer func() { Drivers = oldDrivers }()
		Drivers["postgres"] = "sqltest"

		ds := &SQLDriver{Config: cu.IM{}}
		connStr := "postgres://unique-test-conn:5432/db"

		err = ds.CreateConnection("test-alias", connStr)
		if err != nil {
			t.Fatalf("CreateConnection() error = %v, want nil", err)
		}

		if ds.engine != "postgres" {
			t.Errorf("CreateConnection() engine = %s, want postgres", ds.engine)
		}
		if !ds.shared {
			t.Errorf("CreateConnection() shared = %v, want true", ds.shared)
		}
		if ds.alias != "test-alias" {
			t.Errorf("CreateConnection() alias = %s, want test-alias", ds.alias)
		}
	})
}

func TestSQLDriver_SetConfig(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		conf cu.IM
	}{
		{
			name: "set config",
			conf: cu.IM{
				"key": "value",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: construct the receiver type.
			var ds SQLDriver
			ds.SetConfig(tt.conf)
		})
	}
}
