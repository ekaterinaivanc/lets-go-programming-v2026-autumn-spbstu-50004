package db

import (
	"database/sql"
	"fmt"
)

type Database interface {
	Query(query string, args ...any) (*sql.Rows, error)
}

type DBService struct {
	DB Database
}

func New(database Database) DBService {
	return DBService{DB: database}
}

func (srv DBService) GetNames() ([]string, error) {
	sqlQuery := "SELECT name FROM users"

	rows, err := srv.DB.Query(sqlQuery)
	if err != nil {
		return nil, fmt.Errorf("execute query: %w", err)
	}
	defer rows.Close()

	var result []string

	for rows.Next() {
		var entry string

		if err := rows.Scan(&entry); err != nil {
			return nil, fmt.Errorf("scan row: %w", err)
		}

		result = append(result, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rows: %w", err)
	}

	return result, nil
}

func (srv DBService) GetUniqueNames() ([]string, error) {
	sqlQuery := "SELECT DISTINCT name FROM users"

	rows, err := srv.DB.Query(sqlQuery)
	if err != nil {
		return nil, fmt.Errorf("execute distinct query: %w", err)
	}
	defer rows.Close()

	var uniqueList []string

	for rows.Next() {
		var item string

		if err := rows.Scan(&item); err != nil {
			return nil, fmt.Errorf("scan distinct row: %w", err)
		}

		uniqueList = append(uniqueList, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate distinct rows: %w", err)
	}

	return uniqueList, nil
}
