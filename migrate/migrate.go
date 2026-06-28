package migrate

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"log"
	"path/filepath"
	"regexp"
)

var (
	db                 *sql.DB
	currentDriver      Driver
	nonEmptyQueryRegex = regexp.MustCompile(`\w+`)
)

// Migrate runs the migrations in scriptsDirectory using the specified driver type
func Migrate(driverType string, dsn string, scriptsDirectory string) error {
	var err error

	currentDriver, err = GetDriver(driverType)
	if err != nil {
		return err
	}

	err = currentDriver.ValidateDSN(dsn)
	if err != nil {
		return err
	}

	db, err = currentDriver.Open(dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		// Database might not exist. Try creating it.
		err = currentDriver.CreateDatabase(dsn)
		if err != nil {
			return fmt.Errorf("unable to ping database: %s", err.Error())
		}
		// Reconnect after creating database
		db, err = currentDriver.Open(dsn)
		if err != nil {
			return err
		}
	}

	err = createMigrationTableIfNotExists()
	if err != nil {
		return fmt.Errorf("failed to create table: %s", err.Error())
	}

	ranScripts, err := getRanScripts()
	if err != nil {
		return fmt.Errorf("unable to get ran scripts: %s", err.Error())
	}

	files, err := getScriptFiles(scriptsDirectory)
	if err != nil {
		return fmt.Errorf("unable to find scripts: %s", err.Error())
	}

	err = runNewMigrationScripts(ranScripts, scriptsDirectory, files)
	if err != nil {
		return fmt.Errorf("unable to run all scripts: %s", err.Error())
	}

	return nil
}

func createMigrationTableIfNotExists() error {
	exists, err := currentDriver.TableExists(db, "migrations")
	if err != nil {
		return err
	}

	if !exists {
		err = currentDriver.CreateMigrationsTable(db)
		if err != nil {
			return err
		}
	}

	return nil
}

func getRanScripts() (scripts map[string]bool, err error) {
	scripts = make(map[string]bool)

	rows, err := db.Query(getRanMigrationsSQL)
	if err != nil {
		return scripts, err
	}
	defer rows.Close()

	for rows.Next() {
		var scriptName string
		err = rows.Scan(&scriptName)
		if err != nil {
			return scripts, err
		}

		scripts[scriptName] = true
	}

	return scripts, nil
}

func getScriptFiles(directory string) (scripts []string, err error) {
	files, err := ioutil.ReadDir(directory)

	if err != nil {
		return scripts, err
	}

	for _, file := range files {
		if !file.IsDir() {
			scripts = append(scripts, file.Name())
		}
	}

	return scripts, err
}

func runNewMigrationScripts(ranScripts map[string]bool, directory string, files []string) error {
	for _, script := range files {
		if ranScripts[script] {
			log.Printf("Skipping: %s, already ran", script)
			continue
		}

		log.Printf("Running: %s", script)
		err := runScript(filepath.Join(directory, script))
		if err != nil {
			return err
		}

		err = currentDriver.RecordMigration(db, script)
		if err != nil {
			return err
		}
	}

	return nil
}

func runScript(path string) error {
	log.Printf("Reading file: %s", path)

	data, err := ioutil.ReadFile(path)
	if err != nil {
		return fmt.Errorf("unable to read file %s, error: %s", path, err.Error())
	}

	_, err = db.Exec(string(data))
	if err != nil {
		return fmt.Errorf("unable to execute script: %s, error: %s", path, err.Error())
	}

	return nil
}

var getRanMigrationsSQL = `
	SELECT
		script
	FROM migrations
`
