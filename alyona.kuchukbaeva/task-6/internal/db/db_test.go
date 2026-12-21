package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/SoundwaveAI/task-6/internal/db"
)

var errDatabaseFailure = errors.New("database failure")

type dbTestCase struct {
	name        string
	setup       func(mock sqlmock.Sqlmock)
	wantNames   []string
	wantErr     error
	wantErrPart string
}

func buildDBCases(query string) []dbTestCase {
	return []dbTestCase{
		{
			name: "success",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnRows(
					sqlmock.NewRows([]string{"name"}).AddRow("Ivan").AddRow("Gena"),
				)
			},
			wantNames:   []string{"Ivan", "Gena"},
			wantErr:     nil,
			wantErrPart: "",
		},
		{
			name: "empty result",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnRows(sqlmock.NewRows([]string{"name"}))
			},
			wantNames:   nil,
			wantErr:     nil,
			wantErrPart: "",
		},
		{
			name: "query error",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnError(errDatabaseFailure)
			},
			wantNames:   nil,
			wantErr:     errDatabaseFailure,
			wantErrPart: "",
		},
		{
			name: "scan error",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow(nil))
			},
			wantNames:   nil,
			wantErr:     nil,
			wantErrPart: "rows scanning",
		},
		{
			name: "rows error",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnRows(
					sqlmock.NewRows([]string{"name"}).AddRow("Ivan").RowError(0, errDatabaseFailure),
				)
			},
			wantNames:   nil,
			wantErr:     errDatabaseFailure,
			wantErrPart: "",
		},
	}
}

func executeDBCase(t *testing.T, testCase dbTestCase, call func(db.DBService) ([]string, error)) {
	t.Helper()

	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)

	defer func() { _ = mockDB.Close() }()

	testCase.setup(mock)

	names, err := call(db.New(mockDB))

	switch {
	case testCase.wantErr != nil:
		require.ErrorIs(t, err, testCase.wantErr)
		require.Nil(t, names)
	case testCase.wantErrPart != "":
		require.ErrorContains(t, err, testCase.wantErrPart)
		require.Nil(t, names)
	default:
		require.NoError(t, err)
		require.Equal(t, testCase.wantNames, names)
	}

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for _, testCase := range buildDBCases("SELECT name FROM users") {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			executeDBCase(t, testCase, func(srv db.DBService) ([]string, error) {
				return srv.GetNames()
			})
		})
	}
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	for _, testCase := range buildDBCases("SELECT DISTINCT name FROM users") {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			executeDBCase(t, testCase, func(srv db.DBService) ([]string, error) {
				return srv.GetUniqueNames()
			})
		})
	}
}
