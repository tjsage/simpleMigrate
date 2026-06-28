package migrate

import (
	"io/ioutil"
	"log"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetFiles(t *testing.T) {
	files, err := getScriptFiles("../testScripts")

	assert.Equal(t, nil, err)
	assert.Equal(t, 1, len(files))
	assert.Equal(t, "001_init.sql", files[0])
}

func TestMigration(t *testing.T) {
	dsn := os.Getenv("SIMPLE_MIGRATE_DSN")
	driver := os.Getenv("SIMPLE_MIGRATE_DRIVER")
	if driver == "" {
		driver = "mysql"
	}
	// defer cleanup(dsn, driver)

	// Run migration process once.
	err := Migrate(driver, dsn, "../testScripts")
	assert.Equal(t, nil, err)

	// Add another test file, run through it again.
	testScript := getTestScript(driver)
	err = ioutil.WriteFile("../testScripts/002_ADD_CAT.sql", []byte(testScript), 0777)
	assert.Equal(t, nil, err)

	// Run second time
	err = Migrate(driver, dsn, "../testScripts")
	assert.Equal(t, nil, err)

}

func getTestScript(driver string) string {
	if driver == "postgres" {
		return `
	CREATE TABLE Cats (
		CatID SERIAL PRIMARY KEY,
		Name VARCHAR(255) NOT NULL
	);
`
	}
	return `
	CREATE TABLE Cats (
		CatID INT PRIMARY KEY NOT NULL AUTO_INCREMENT,
		Name VARCHAR(255) NOT NULL
	);
`
}

func cleanup(dsn string, driver string) {
	d, _ := GetDriver(driver)
	db, err := d.Open(dsn)
	if err != nil {
		log.Printf("[ERROR] Error opening db connection: %s", err.Error())
	}
	defer db.Close()

	_, err = db.Exec("DROP TABLE DUCKS")
	if err != nil {
		log.Printf("[ERROR] Failed to drop test table DUCKS: %s", err.Error())
	}

	_, err = db.Exec("DROP TABLE CATS")
	if err != nil {
		log.Printf("[ERROR] Failed to drop table CATS: %s", err.Error())
	}

	err = os.Remove("../testScripts/002_ADD_CAT.sql")
	if err != nil {
		log.Printf("[ERROR] FAiled to remove test script 2: %s", err.Error())
	}

}
