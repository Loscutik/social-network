package sqlite

import (
	"database/sql"
	"fmt"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/queries"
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

func InitDB(test bool) (*queries.DBModel, error) { // have go-migrate run all the up migrations
	var err error
	if test {
		return CreateTestDB()
	}

	DB, err := OpenDatabase(DBFileName)
	if err != nil {
		return nil, err
	}

	dbModel := &queries.DBModel{DB: DB}
	if err := applyUpMigrations(dbModel.DB, MigratePath); err != nil { // this migrates all the way to the latest version
		return nil, err
	}
	/* if err := applySpecificMigrations(0); err != nil && err != migrate.ErrNoChange { // this migrates either up or down from the current ver based on the number argument, <0 migrates down versions, >0 migrates up.
		log.Fatal(err)
	} */
	return dbModel, nil
}

func OpenDatabase(fileName string) (*sql.DB, error) {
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

func deleteTestDataFromDB(db *sql.DB) error {
	return applyDownMigrations(db, MigrateTestDB)
}

func dropDB(db *sql.DB) error {
	return applyDownMigrations(db, MigratePath)
}

func applyUpMigrations(db *sql.DB, path string) error {
	driver, err := sqlite3.WithInstance(db, &sqlite3.Config{})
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
func applyDownMigrations(db *sql.DB, path string) error {
	driver, err := sqlite3.WithInstance(db, &sqlite3.Config{})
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

func applySpecificMigrations(db *sql.DB, amount int) error {
	driver, err := sqlite3.WithInstance(db, &sqlite3.Config{})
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
func FillInTestDB(db *queries.DBModel, path string, version int) error {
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

func CreateDB(fileDB, createMigrationPath, dataMigrationPath string, dataVersion int) (*queries.DBModel, error) {
	var err error
	DB, err := OpenDatabase(fileDB)
	if err != nil {
		return nil, fmt.Errorf("open database %s failed: %v", fileDB, err)
	}

	dbModel := &queries.DBModel{DB: DB}
	if err := applyUpMigrations(dbModel.DB, createMigrationPath); err != nil { // this migrates all the way to the latest version
		return nil, fmt.Errorf("apply up migration from %v failed: %v", createMigrationPath, err)
	}

	err = FillInTestDB(dbModel, dataMigrationPath, dataVersion)
	return dbModel, err
}

func CreateTestDB() (*queries.DBModel, error) {
	DB, err := OpenDatabase(TestDB)
	if err != nil {
		return nil, err
	}

	dbModel := &queries.DBModel{DB: DB}

	ok := dbModel.CheckExistingTable("schema_migrations")
	if ok {
		migr, err := dbModel.GetMigrationVersion()
		if err == nil && migr.Version > 1000 {
			return dbModel, nil
		}
	}

	if err := applyUpMigrations(dbModel.DB, MigratePath); err != nil { // this migrates all the way to the latest version
		return nil, fmt.Errorf("apply up migration from %v failed: %v", MigratePath, err)
	}

	err = FillInTestDB(dbModel, MigrateTestDB, 1000)
	return dbModel, err
}
