package db_test

import (
	"errors"
	"testing"

	"github.com/AlbertoFernando10/lets-go-programming-v2026-autumn-spbstu-50004/alberto.fernando/task-6/internal/db"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

var (
	errSelect = errors.New("select execution error")
	errCursor = errors.New("cursor reading error")
)

type dbTestRow struct {
	testName    string
	rowsData    []any
	queryErr    error
	rowsErr     error
	expectError bool
	expected    []string
}

func runDBTests(t *testing.T, query string, getMethod func(db.DBService) ([]string, error)) {
	t.Helper()

	testTable := []dbTestRow{
		{
			testName: "valid_rows",
			rowsData: []any{"Sofia", "Artem"},
			expected: []string{"Sofia", "Artem"},
		},
		{
			testName:    "select_error",
			queryErr:    errSelect,
			expectError: true,
		},
		{
			testName:    "scan_error",
			rowsData:    []any{nil},
			expectError: true,
		},
		{
			testName:    "cursor_error",
			rowsData:    []any{"Sofia"},
			rowsErr:     errCursor,
			expectError: true,
		},
	}

	for _, testRow := range testTable {
		t.Run(testRow.testName, func(subT *testing.T) {
			subT.Parallel()

			mockDB, dbMock, errOpen := sqlmock.New()
			require.NoError(subT, errOpen)

			defer func() { _ = mockDB.Close() }()

			expectedQuery := dbMock.ExpectQuery(query)
			if testRow.queryErr != nil {
				expectedQuery.WillReturnError(testRow.queryErr)
			} else {
				mockRows := sqlmock.NewRows([]string{"name"})
				for _, item := range testRow.rowsData {
					mockRows.AddRow(item)
				}

				if testRow.rowsErr != nil {
					mockRows.RowError(0, testRow.rowsErr)
				}

				expectedQuery.WillReturnRows(mockRows)
			}

			actual, errCall := getMethod(db.New(mockDB))
			if testRow.expectError {
				require.Error(subT, errCall)
				require.Nil(subT, actual)
			} else {
				require.NoError(subT, errCall)
				require.Equal(subT, testRow.expected, actual)
			}

			require.NoError(subT, dbMock.ExpectationsWereMet())
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	runDBTests(t, "SELECT name FROM users", func(service db.DBService) ([]string, error) {
		return service.GetNames()
	})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	runDBTests(t, "SELECT DISTINCT name FROM users", func(service db.DBService) ([]string, error) {
		return service.GetUniqueNames()
	})
}
