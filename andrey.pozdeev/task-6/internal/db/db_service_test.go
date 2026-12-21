package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/ryouta25/task-6/internal/db"
)

const (
	sqlSelectAll      = "SELECT name FROM users"
	sqlSelectDistinct = "SELECT DISTINCT name FROM users"
	colName           = "name"
)

var (
	errDBQuery = errors.New("database query failed")
	errDBIter  = errors.New("row iteration failed")
)

func TestDBService_GetNames(t *testing.T) {
	t.Parallel()

	executeNamesSuite(t, sqlSelectAll, func(srv db.DBService) ([]string, error) {
		return srv.GetNames()
	})
}

func TestDBService_GetUniqueNames(t *testing.T) {
	t.Parallel()

	executeNamesSuite(t, sqlSelectDistinct, func(srv db.DBService) ([]string, error) {
		return srv.GetUniqueNames()
	})
}

func executeNamesSuite(
	t *testing.T,
	expectedQuery string,
	callFunc func(srv db.DBService) ([]string, error),
) {
	t.Helper()

	cases := []struct {
		title     string
		mockRows  *sqlmock.Rows
		queryErr  error
		wantNames []string
		wantErr   bool
	}{
		{
			title: "valid rows",
			mockRows: sqlmock.NewRows([]string{colName}).
				AddRow("Andrey").
				AddRow("Ivan"),
			queryErr:  nil,
			wantNames: []string{"Andrey", "Ivan"},
			wantErr:   false,
		},
		{
			title:     "query failure",
			mockRows:  nil,
			queryErr:  errDBQuery,
			wantNames: nil,
			wantErr:   true,
		},
		{
			title: "scan failure",
			mockRows: sqlmock.NewRows([]string{colName}).
				AddRow(nil),
			queryErr:  nil,
			wantNames: nil,
			wantErr:   true,
		},
		{
			title: "iteration failure",
			mockRows: sqlmock.NewRows([]string{colName}).
				AddRow("Andrey").
				RowError(0, errDBIter),
			queryErr:  nil,
			wantNames: nil,
			wantErr:   true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.title, func(t *testing.T) {
			t.Parallel()

			stubDB, sqlMock, err := sqlmock.New()
			require.NoError(t, err)

			defer stubDB.Close()

			srv := db.New(stubDB)

			expectation := sqlMock.ExpectQuery(expectedQuery)
			if tc.queryErr != nil {
				expectation.WillReturnError(tc.queryErr)
			} else {
				expectation.WillReturnRows(tc.mockRows)
			}

			gotNames, err := callFunc(srv)

			if tc.wantErr {
				require.Error(t, err)
				require.Nil(t, gotNames)
			} else {
				require.NoError(t, err)
				require.ElementsMatch(t, tc.wantNames, gotNames)
			}

			require.NoError(t, sqlMock.ExpectationsWereMet())
		})
	}
}
