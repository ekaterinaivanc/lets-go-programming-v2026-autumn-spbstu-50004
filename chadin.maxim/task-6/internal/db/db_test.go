package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/maxchadin/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

var (
	errQuery = errors.New("query failed")
	errRow   = errors.New("row iteration failed")
)

func TestGetNames(t *testing.T) {
	t.Parallel()

	query := "SELECT name FROM users"

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err)
		defer mockDB.Close()

		service := db.New(mockDB)
		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Alice").
			AddRow("Bob")

		mock.ExpectQuery(query).WillReturnRows(rows)

		names, err := service.GetNames()
		require.NoError(t, err)
		require.Equal(t, []string{"Alice", "Bob"}, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("query error", func(t *testing.T) {
		t.Parallel()

		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err)
		defer mockDB.Close()

		service := db.New(mockDB)

		mock.ExpectQuery(query).WillReturnError(errQuery)

		names, err := service.GetNames()
		require.ErrorIs(t, err, errQuery)
		require.Nil(t, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()

		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err)
		defer mockDB.Close()

		service := db.New(mockDB)
		rows := sqlmock.NewRows([]string{"name"}).
			AddRow(nil)

		mock.ExpectQuery(query).WillReturnRows(rows)

		names, err := service.GetNames()
		require.ErrorContains(t, err, "rows scanning")
		require.Nil(t, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("rows error", func(t *testing.T) {
		t.Parallel()

		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err)
		defer mockDB.Close()

		service := db.New(mockDB)
		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Alice").
			RowError(0, errRow)

		mock.ExpectQuery(query).WillReturnRows(rows)

		names, err := service.GetNames()
		require.ErrorIs(t, err, errRow)
		require.Nil(t, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	query := "SELECT DISTINCT name FROM users"

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err)
		defer mockDB.Close()

		service := db.New(mockDB)
		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Alice").
			AddRow("Charlie")

		mock.ExpectQuery(query).WillReturnRows(rows)

		names, err := service.GetUniqueNames()
		require.NoError(t, err)
		require.Equal(t, []string{"Alice", "Charlie"}, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("query error", func(t *testing.T) {
		t.Parallel()

		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err)
		defer mockDB.Close()

		service := db.New(mockDB)

		mock.ExpectQuery(query).WillReturnError(errQuery)

		names, err := service.GetUniqueNames()
		require.ErrorIs(t, err, errQuery)
		require.Nil(t, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()

		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err)
		defer mockDB.Close()

		service := db.New(mockDB)
		rows := sqlmock.NewRows([]string{"name"}).
			AddRow(nil)

		mock.ExpectQuery(query).WillReturnRows(rows)

		names, err := service.GetUniqueNames()
		require.ErrorContains(t, err, "rows scanning")
		require.Nil(t, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("rows error", func(t *testing.T) {
		t.Parallel()

		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err)
		defer mockDB.Close()

		service := db.New(mockDB)
		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Alice").
			RowError(0, errRow)

		mock.ExpectQuery(query).WillReturnRows(rows)

		names, err := service.GetUniqueNames()
		require.ErrorIs(t, err, errRow)
		require.Nil(t, names)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}
