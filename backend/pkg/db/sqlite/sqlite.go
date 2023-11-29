package sqlite

import (
	"database/sql"
	"errors"
	"fmt"
	"os"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/models"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database"
	"github.com/golang-migrate/migrate/v4/database/sqlite3"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/mattn/go-sqlite3"
)

const (
	DBFileName  = "pkg/db/social-network.db"
	MigratePath = "pkg/db/migrations/sqlite"
)

var DB *sql.DB // TODO move to DBModel
type DBModel struct {
	DB *sql.DB
}

func InitDB() (*DBModel, error) { // have go-migrate run all the up migrations
	var err error
	DB, err = openDatabase(DBFileName)
	if err != nil {
		return nil, err
	}

	dbModel := &DBModel{DB: DB}
	if err := dbModel.applyUpMigrations(); err != nil { // this migrates all the way to the latest version
		return nil, err
	}
	/* if err := applySpecificMigrations(0); err != nil && err != migrate.ErrNoChange { // this migrates either up or down from the current ver based on the number argument, <0 migrates down versions, >0 migrates up.
		log.Fatal(err)
	} */
	return dbModel, nil
}

func openDatabase(fileName string) (*sql.DB, error) {
	// init pull (not connection)
	db, err := sql.Open("sqlite3", fmt.Sprintf("file:%s?_foreign_keys=on", fileName))
	if err != nil {
		return nil, err
	}

	// check connection (create and check)
	err = db.Ping()
	if err != nil {
		return nil, err
	}

	return db, nil
}

func (f *DBModel) applyUpMigrations() error {
	driver, err := sqlite3.WithInstance(f.DB, &sqlite3.Config{})
	if err != nil {
		return fmt.Errorf("error opening driver: %v", err)
	}

	migration, err := migrate.NewWithDatabaseInstance(
		"file://"+MigratePath,
		"sqlite3", driver)
	if err != nil {
		return fmt.Errorf("error creating instance: %v", err)
	}

	if err = migration.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("error migrating database: %v", err)
	}
	return nil
}

func (f *DBModel) applySpecificMigrations(amount int) error {
	driver, err := sqlite3.WithInstance(f.DB, &sqlite3.Config{})
	if err != nil {
		return fmt.Errorf("error opening driver: %v", err)
	}

	migration, err := migrate.NewWithDatabaseInstance(
		"file://"+MigratePath,
		"sqlite3", driver)
	if err != nil {
		return fmt.Errorf("error creating instance: %v", err)
	}

	if err = migration.Steps(amount); err != nil && err != migrate.ErrNoChange { // if there is no change, then it continues starting the DB
		return fmt.Errorf("error migrating database: %v", err)
	}

	return nil
}

func handleErrAndCloseDB(db *sql.DB, operation string, err error) error {
	errClose := db.Close()
	if errClose != nil {
		return fmt.Errorf("'%s' failed: %w, unable to close DB: %w", operation, err, errClose)
	}
	return fmt.Errorf("DB was closed cause the '%s' failed: %w", operation, err)
}

/*
	TODO it

fills in the DB with data from the given file
*/
func (f *DBModel) FillInTestDB(fileName string, params ...any) error {
	query, err := os.ReadFile(fileName)
	if err != nil {
		return fmt.Errorf("reading '%s' faild: %w", fileName, err)
	}
	// use a  transaction
	tx, err := f.DB.Begin()
	if err != nil {
		return fmt.Errorf("table filling failed: transaction begin faild: %w", err) // close DB and return error
	}

	// try exec transaction
	_, errExec := tx.Exec(string(query), params...)
	if errExec != nil {
		errRoll := tx.Rollback()
		if errRoll != nil {
			return fmt.Errorf("table filling failed: %w, unable to rollback the transaction: %w", errExec, errRoll)
		}
		return fmt.Errorf("table filling failed: transaction execute faild: %w", errExec)
	}

	// if the transaction was a success
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("table filling failed: transaction commit faild: %w", err)
	}

	return nil
}

/*
checks if the value exists in the table's field and returns the number of rows where the value was found
*/
func (f *DBModel) checkExisting(table, field, value string) error {
	q := `SELECT ` + field + ` FROM ` + table + ` WHERE ` + field + ` = ?`
	row := f.DB.QueryRow(q, value)
	var tmp string
	return row.Scan(&tmp)
}

/*
checks the res and returns error=nil if only 1 row had been affected,
in the other cases returns  ErrNoRecord (for 0 rows), or ErrTooManyRecords (for more than 1)
*/
func (f *DBModel) checkUnique(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 1 {
		return nil
	}
	if n == 0 {
		return models.ErrNoRecord
	}
	if n > 1 {
		return models.ErrTooManyRecords
	}
	return errors.New("negative number of rows")
}
