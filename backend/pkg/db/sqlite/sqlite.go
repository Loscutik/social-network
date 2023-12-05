package sqlite

import (
	"database/sql"
	"errors"
	"fmt"
	"log"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/models"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database"
	"github.com/golang-migrate/migrate/v4/database/sqlite3"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/mattn/go-sqlite3"
)

const (
	DBFileName    = "pkg/db/social-network.db"
	TestDB        = "pkg/db/testDB.db"
	MigratePath   = "pkg/db/migrations/sqlite"
	MigrateTestDB = "pkg/db/migrations/testDB"
)

var DB *sql.DB // TODO move to DBModel
type DBModel struct {
	DB *sql.DB
}

func InitDB(test bool) (*DBModel, error) { // have go-migrate run all the up migrations
	var err error
	if test {
		return CreateTestDB()
	}

	DB, err := openDatabase(DBFileName)
	if err != nil {
		return nil, err
	}

	dbModel := &DBModel{DB: DB}
	if err := dbModel.applyUpMigrations(MigratePath); err != nil { // this migrates all the way to the latest version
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

func (db *DBModel) deleteTestDataFromDB() error {
	return db.applyDownMigrations(MigrateTestDB)
}

func (db *DBModel) dropDB() error {
	return db.applyDownMigrations(MigratePath)
}

func (db *DBModel) applyUpMigrations(path string) error {
	driver, err := sqlite3.WithInstance(db.DB, &sqlite3.Config{})
	if err != nil {
		return fmt.Errorf("error opening driver: %v", err)
	}

	migration, err := migrate.NewWithDatabaseInstance(
		"file://"+path,
		"sqlite3", driver)
	if err != nil {
		return fmt.Errorf("error creating instance: %v", err)
	}

	if err = migration.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("error migrating database: %v", err)
	}
	return nil
}

// TODO test it - possible file 1000_migrat is needed in migrations/sqlite
func (db *DBModel) applyDownMigrations(path string) error {
	driver, err := sqlite3.WithInstance(db.DB, &sqlite3.Config{})
	if err != nil {
		return fmt.Errorf("error opening driver: %v", err)
	}

	migration, err := migrate.NewWithDatabaseInstance(
		"file://"+path,
		"sqlite3", driver)
	if err != nil {
		return fmt.Errorf("error creating instance: %v", err)
	}

	if err = migration.Down(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("error migrating database: %v", err)
	}
	return nil
}

func (db *DBModel) applySpecificMigrations(amount int) error {
	driver, err := sqlite3.WithInstance(db.DB, &sqlite3.Config{})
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
fills in the DB with data from the given file
*/
func (db *DBModel) FillInTestDB(path string, version int) error {
	driver, err := sqlite3.WithInstance(db.DB, &sqlite3.Config{})
	if err != nil {
		return fmt.Errorf("filling DB: error opening driver: %v", err)
	}

	migration, err := migrate.NewWithDatabaseInstance(
		"file://"+path,
		"sqlite3", driver)
	if err != nil {
		return fmt.Errorf("filling DB: error creating instance: %v", err)
	}

	err = migration.Force(version)
	if err != nil {
		return fmt.Errorf("filling DB: error forcing the version of database: %v", err)
	}

	if err = migration.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("filling DB: error migrating from %s : %v", path, err)
	}
	return nil
}

func CreateDB(fileDB, createMigrationPath, dataMigrationPath string, dataVersion int) (*DBModel, error) {
	var err error
	DB, err := openDatabase(fileDB)
	if err != nil {
		return nil, fmt.Errorf("open database %s failed: %v", fileDB, err)
	}

	dbModel := &DBModel{DB: DB}
	if err := dbModel.applyUpMigrations(createMigrationPath); err != nil { // this migrates all the way to the latest version
		return nil, fmt.Errorf("apply up migration from %v failed: %v", createMigrationPath, err)
	}

	err = dbModel.FillInTestDB(dataMigrationPath, dataVersion)
	return dbModel, err
}

func CreateTestDB() (*DBModel, error) {
	DB, err := openDatabase(TestDB)
	if err != nil {
		return nil, err
	}

	dbModel := &DBModel{DB: DB}

	ok := dbModel.checkExistingTable("schema_migrations")
	if ok {
		migr, err := dbModel.getMigrationVersion()
		if err == nil && migr.Version > 1000 {
			return dbModel, nil
		}
	}

	if err := dbModel.applyUpMigrations(MigratePath); err != nil { // this migrates all the way to the latest version
		return nil, fmt.Errorf("apply up migration from %v failed: %v", MigratePath, err)
	}

	err = dbModel.FillInTestDB(MigrateTestDB, 1000)
	return dbModel, err
}

/*
checks if the table exists in DB
*/
func (db *DBModel) checkExistingTable(tableName string) bool {
	row := db.DB.QueryRow(`SELECT  name FROM sqlite_master WHERE type='table' AND name = ?`, tableName)

	var tmp string
	err := row.Scan(&tmp)

	if err == sql.ErrNoRows {
		return false
	}
	if err != nil {
		log.Fatalf("sqlite failed to scan: %v", err)
	}
	return true
}

func (db *DBModel) getMigrationVersion() (models.Migration, error) {
	row := db.DB.QueryRow(`SELECT * FROM schema_migrations`)

	var migr models.Migration

	err := row.Scan(&migr.Version, &migr.Dirty)
	if err != nil {
		log.Printf("sqlite failed to scan: %v", err)
		return migr, err
	}

	return migr, nil
}

/*
checks if the value exists in the table's field and returns the number of rows where the value was found
*/
func (db *DBModel) checkExisting(table, field, value string) error {
	q := `SELECT ` + field + ` FROM ` + table + ` WHERE ` + field + ` = ?`
	row := db.DB.QueryRow(q, value)
	var tmp string
	return row.Scan(&tmp)
}

/*
checks the res and returns error=nil if only 1 row had been affected,
in the other cases returns  ErrNoRecord (for 0 rows), or ErrTooManyRecords (for more than 1)
*/
func (db *DBModel) checkUnique(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 1 {
		return nil
	}
	if n == 0 {
		return models.ErrNoRecords
	}
	if n > 1 {
		return models.ErrTooManyRecords
	}
	return errors.New("negative number of rows")
}
