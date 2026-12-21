package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/FShaaM/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

var (
	errQueryFailed = errors.New("query execution failed")
	errRowsCursor  = errors.New("rows iteration failed")
)

func TestDBService_GetNames(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name          string
		mockRows      *sqlmock.Rows
		queryErr      error
		expectedNames []string
		expectedErr   error
		errContains   string
	}

	testCases := []testCase{
		{
			name:          "success",
			mockRows:      sqlmock.NewRows([]string{"name"}).AddRow("Alice").AddRow("Bob"),
			expectedNames: []string{"Alice", "Bob"},
		},
		{
			name:        "query error",
			queryErr:    errQueryFailed,
			expectedErr: errQueryFailed,
			errContains: "db query",
		},
		{
			name:        "scan error",
			mockRows:    sqlmock.NewRows([]string{"name"}).AddRow(nil),
			errContains: "rows scanning",
		},
		{
			name:        "rows iteration error",
			mockRows:    sqlmock.NewRows([]string{"name"}).AddRow("Alice").RowError(0, errRowsCursor),
			expectedErr: errRowsCursor,
			errContains: "rows error",
		},
	}

	for _, currentCase := range testCases {
		t.Run(currentCase.name, func(subTest *testing.T) {
			subTest.Parallel()

			database, sqlMock, err := sqlmock.New()
			require.NoError(subTest, err)

			defer func() {
				_ = database.Close()
			}()

			expectedQuery := sqlMock.ExpectQuery("SELECT name FROM users")
			if currentCase.queryErr != nil {
				expectedQuery.WillReturnError(currentCase.queryErr)
			} else {
				expectedQuery.WillReturnRows(currentCase.mockRows)
			}

			service := db.New(database)
			actualNames, err := service.GetNames()

			if currentCase.errContains != "" {
				require.Error(subTest, err)
				require.ErrorContains(subTest, err, currentCase.errContains)

				if currentCase.expectedErr != nil {
					require.ErrorIs(subTest, err, currentCase.expectedErr)
				}

				require.Nil(subTest, actualNames)
			} else {
				require.NoError(subTest, err)
				require.Equal(subTest, currentCase.expectedNames, actualNames)
			}

			require.NoError(subTest, sqlMock.ExpectationsWereMet())
		})
	}
}

func TestDBService_GetUniqueNames(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name          string
		mockRows      *sqlmock.Rows
		queryErr      error
		expectedNames []string
		expectedErr   error
		errContains   string
	}

	testCases := []testCase{
		{
			name:          "success",
			mockRows:      sqlmock.NewRows([]string{"name"}).AddRow("Alice").AddRow("Charlie"),
			expectedNames: []string{"Alice", "Charlie"},
		},
		{
			name:        "query error",
			queryErr:    errQueryFailed,
			expectedErr: errQueryFailed,
			errContains: "db query",
		},
		{
			name:        "scan error",
			mockRows:    sqlmock.NewRows([]string{"name"}).AddRow(nil),
			errContains: "rows scanning",
		},
		{
			name:        "rows iteration error",
			mockRows:    sqlmock.NewRows([]string{"name"}).AddRow("Alice").RowError(0, errRowsCursor),
			expectedErr: errRowsCursor,
			errContains: "rows error",
		},
	}

	for _, currentCase := range testCases {
		t.Run(currentCase.name, func(subTest *testing.T) {
			subTest.Parallel()

			database, sqlMock, err := sqlmock.New()
			require.NoError(subTest, err)

			defer func() {
				_ = database.Close()
			}()

			expectedQuery := sqlMock.ExpectQuery("SELECT DISTINCT name FROM users")
			if currentCase.queryErr != nil {
				expectedQuery.WillReturnError(currentCase.queryErr)
			} else {
				expectedQuery.WillReturnRows(currentCase.mockRows)
			}

			service := db.New(database)
			actualNames, err := service.GetUniqueNames()

			if currentCase.errContains != "" {
				require.Error(subTest, err)
				require.ErrorContains(subTest, err, currentCase.errContains)

				if currentCase.expectedErr != nil {
					require.ErrorIs(subTest, err, currentCase.expectedErr)
				}

				require.Nil(subTest, actualNames)
			} else {
				require.NoError(subTest, err)
				require.Equal(subTest, currentCase.expectedNames, actualNames)
			}

			require.NoError(subTest, sqlMock.ExpectationsWereMet())
		})
	}
}
