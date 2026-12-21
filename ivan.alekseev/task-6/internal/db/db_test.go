package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/alekseev-ii/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

var (
	errQuery = errors.New("query error")
	errRow   = errors.New("row err")
)

func TestNew(t *testing.T) {
	t.Parallel()

	t.Run("testNew", func(t *testing.T) {
		t.Parallel()

		mockDB, mock, _ := sqlmock.New()
		defer mock.ExpectClose()

		db.New(mockDB)
	})
}

func TestDBService_GetNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		rows     *sqlmock.Rows
		queryErr error
		want     []string
		wantErr  bool
	}{
		{
			name: "success",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("name0").
				AddRow("name1"),
			queryErr: nil,
			want:     []string{"name0", "name1"},
			wantErr:  false,
		},
		{
			name:     "query error",
			rows:     nil,
			queryErr: errQuery,
			want:     nil,
			wantErr:  true,
		},
		{
			name:     "scan error",
			rows:     sqlmock.NewRows([]string{"name"}).AddRow(nil),
			queryErr: nil,
			want:     nil,
			wantErr:  true,
		},
		{
			name: "next error",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("name0").
				AddRow("name1").
				RowError(1, errRow),
			queryErr: nil,
			want:     nil,
			wantErr:  true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer mock.ExpectClose()

			exp := mock.ExpectQuery("SELECT name FROM users")

			if testCase.queryErr != nil {
				exp.WillReturnError(testCase.queryErr)
			} else {
				exp.WillReturnRows(testCase.rows)
			}

			got, err := db.New(mockDB).GetNames()

			if testCase.wantErr {
				require.Error(t, err)
				require.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, testCase.want, got)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestDBService_GetUniqueNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		rows     *sqlmock.Rows
		queryErr error
		want     []string
		wantErr  bool
	}{
		{
			name: "success",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("name0").
				AddRow("name1"),
			queryErr: nil,
			want:     []string{"name0", "name1"},
			wantErr:  false,
		},
		{
			name:     "query error",
			rows:     nil,
			queryErr: errQuery,
			want:     nil,
			wantErr:  true,
		},
		{
			name:     "scan error",
			rows:     sqlmock.NewRows([]string{"name"}).AddRow(nil),
			queryErr: nil,
			want:     nil,
			wantErr:  true,
		},
		{
			name: "next error",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("name0").
				AddRow("name1").
				RowError(1, errRow),
			queryErr: nil,
			want:     nil,
			wantErr:  true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer mock.ExpectClose()

			exp := mock.ExpectQuery("SELECT DISTINCT name FROM users")

			if testCase.queryErr != nil {
				exp.WillReturnError(testCase.queryErr)
			} else {
				exp.WillReturnRows(testCase.rows)
			}

			got, err := db.New(mockDB).GetUniqueNames()

			if testCase.wantErr {
				require.Error(t, err)
				require.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, testCase.want, got)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
