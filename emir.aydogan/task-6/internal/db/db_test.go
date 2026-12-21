package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/emiraydgn/lets-go-programming-v2026-autumn-spbstu-50004/emir.aydogan/task-6/internal/db"
)

var (
	errQuery   = errors.New("database connection lost")
	errRowRead = errors.New("row read interrupted")
)

func TestNamesQueries(t *testing.T) {
	t.Parallel()

	queries := []struct {
		name  string
		sql   string
		run   func(db.DBService) ([]string, error)
		names []string
	}{
		{"get names", "SELECT name FROM users", db.DBService.GetNames, []string{"Ada", "Ada", "Linus"}},
		{"get unique names", "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames, []string{"Ada", "Linus"}},
	}

	for _, query := range queries {
		t.Run(query.name, func(t *testing.T) {
			t.Parallel()

			tests := []struct {
				name     string
				rows     *sqlmock.Rows
				queryErr error
				want     []string
				errText  string
				cause    error
			}{
				{name: "returns names", rows: mockNameRows(query.names...), want: query.names},
				{name: "empty result", rows: mockNameRows()},
				{name: "query error", queryErr: errQuery, errText: "db query: ", cause: errQuery},
				{name: "scan error", rows: mockNameRows().AddRow(nil), errText: "rows scanning: "},
				{
					name:    "iteration error after first row",
					rows:    mockNameRows("Ada", "Linus").RowError(1, errRowRead),
					errText: "rows error: ",
					cause:   errRowRead,
				},
			}

			for _, test := range tests {
				t.Run(test.name, func(t *testing.T) {
					t.Parallel()

					conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
					require.NoError(t, err)
					t.Cleanup(func() {
						mock.ExpectClose()
						require.NoError(t, conn.Close())
					})

					expected := mock.ExpectQuery(query.sql).WithoutArgs()
					if test.queryErr != nil {
						expected.WillReturnError(test.queryErr)
					} else {
						expected.WillReturnRows(test.rows).RowsWillBeClosed()
					}

					got, err := query.run(db.New(conn))
					if test.errText == "" {
						require.NoError(t, err)
					} else {
						require.ErrorContains(t, err, test.errText)
					}

					if test.cause != nil {
						require.ErrorIs(t, err, test.cause)
					}

					require.Equal(t, test.want, got)
					require.NoError(t, mock.ExpectationsWereMet())
				})
			}
		})
	}
}

func mockNameRows(names ...string) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"name"})
	for _, name := range names {
		rows.AddRow(name)
	}

	return rows
}
