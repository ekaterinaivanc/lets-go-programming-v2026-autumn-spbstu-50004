package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/knopkloop/task-6/internal/db"
)

const (
	queryGetNames       = "SELECT name FROM users"
	queryGetUniqueNames = "SELECT DISTINCT name FROM users"
	columnName          = "name"
)

var (
	errQueryFailed = errors.New("query failed")
	errRowFailed   = errors.New("row iteration failed")
)

func TestDBService_GetNames(t *testing.T) {
	t.Parallel()

	runSelectNamesTest(t, queryGetNames, func(service db.DBService) ([]string, error) {
		return service.GetNames()
	})
}

func TestDBService_GetUniqueNames(t *testing.T) {
	t.Parallel()

	runSelectNamesTest(t, queryGetUniqueNames, func(service db.DBService) ([]string, error) {
		return service.GetUniqueNames()
	})
}

func runSelectNamesTest(
	t *testing.T,
	expectedSQL string,
	action func(service db.DBService) ([]string, error),
) {
	t.Helper()

	testCases := []struct {
		name        string
		rows        *sqlmock.Rows
		queryErr    error
		expected    []string
		expectError bool
	}{
		{
			name: "success",
			rows: sqlmock.NewRows([]string{columnName}).
				AddRow("Ruslan").
				AddRow("Andrew"),
			queryErr:    nil,
			expected:    []string{"Ruslan", "Andrew"},
			expectError: false,
		},
		{
			name:        "query error",
			rows:        nil,
			queryErr:    errQueryFailed,
			expected:    nil,
			expectError: true,
		},
		{
			name: "scan error",
			rows: sqlmock.NewRows([]string{columnName}).
				AddRow(nil),
			queryErr:    nil,
			expected:    nil,
			expectError: true,
		},
		{
			name: "rows error",
			rows: sqlmock.NewRows([]string{columnName}).
				AddRow("Ruslan").
				RowError(0, errRowFailed),
			queryErr:    nil,
			expected:    nil,
			expectError: true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			defer mockDB.Close()

			service := db.New(mockDB)

			expectedQuery := mock.ExpectQuery(expectedSQL)
			if testCase.queryErr != nil {
				expectedQuery.WillReturnError(testCase.queryErr)
			} else {
				expectedQuery.WillReturnRows(testCase.rows)
			}

			actual, err := action(service)

			if testCase.expectError {
				require.Error(t, err)
				require.Nil(t, actual)
			} else {
				require.NoError(t, err)
				require.ElementsMatch(t, testCase.expected, actual)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
