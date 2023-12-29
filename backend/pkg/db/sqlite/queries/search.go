package queries

import (
	"fmt"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/models"
)

func (dbm *DBModel) GetListOfSearchResults(query string) ([]models.SearchResult, error) {
	results := []models.SearchResult{}
	query = "%" + query + "%"
	q := `SELECT id, title, 'groups'
			FROM groups
			WHERE title LIKE ?
			UNION ALL
			SELECT id, userName, 'profile'
			FROM users
			WHERE userName LIKE ?
	`
	rows, err := dbm.DB.Query(q, query, query)
	if err != nil {
		return results, err
	}
	defer rows.Close()
	for rows.Next() {
		var result models.SearchResult
		err := rows.Scan(&result.ID, &result.Name, &result.EntityType)
		if err != nil {
			return results, fmt.Errorf("GetListOfSearchResults row scan failed: %w", err)
		}

		results = append(results, result)
	}
	return results, nil
}
