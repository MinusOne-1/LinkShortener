package DBstorage

import (
	"LinkShortener/DAL/models"
	"LinkShortener/config"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"

	_ "github.com/lib/pq"
)

type LinkDB struct {
	db *sql.DB
}

// constructor
func NewLinkDB(cfg *config.Config) (*LinkDB, error) {

	if err := ensureDBExists(cfg); err != nil {
		return nil, err
	}
	db, err := sql.Open("postgres", cfg.BuildPostgresURL())
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return &LinkDB{db: db}, nil
}

// adds a new pair of original url and short id into DB
// no checks or validation because I think they should be on the buisnes logic layer(also uniqueness validation assumed from table structure)
func (l *LinkDB) Add(link *models.LinksInfo) error {
	query := `
		INSERT INTO links (short_id, original_url)
		VALUES ($1, $2);
	`

	_, err := l.db.Exec(query, link.ShortID, link.OriginalURL)
	return err
}

// returns original url info based on id
func (l *LinkDB) GetByShortID(shortID string) (*models.LinksInfo, bool) {
	query := `
		SELECT short_id, original_url
		FROM links
		WHERE short_id = $1;
	`

	row := l.db.QueryRow(query, shortID)

	var link models.LinksInfo
	err := row.Scan(&link.ShortID, &link.OriginalURL)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, false
		}
		return nil, false
	}

	return &link, true
}

// returns short id if original url already has one
func (l *LinkDB) GetByOriginalURL(originalURL string) (*models.LinksInfo, bool) {
	query := `
		SELECT short_id, original_url
		FROM links
		WHERE original_url = $1;
	`

	row := l.db.QueryRow(query, originalURL)

	var link models.LinksInfo
	err := row.Scan(&link.ShortID, &link.OriginalURL)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, false
		}
		return nil, false
	}

	return &link, true
}

// checks if there DB with LInks table and creates one if not
func ensureDBExists(cfg *config.Config) error {

	// connect to default postgres database to check if there DB called like in config
	adminURL := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/postgres?sslmode=%s",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		"disable",
	)
	log.Println("Try to connect: ", adminURL)
	db, err := sql.Open("postgres", adminURL)
	if err != nil {
		log.Fatalln(err.Error())
		return err
	}

	// check if DB exists
	exists := false
	query := `
	SELECT EXISTS(
		SELECT 1 FROM pg_database WHERE datname = $1
	);`

	err = db.QueryRow(query, strings.ToLower(cfg.DBName)).Scan(&exists)
	if err != nil {
		log.Fatalln(err.Error())
		return err
	}

	if !exists {
		// create if DB not exists
		log.Println("Try to initialize DB...")
		script, err := os.ReadFile(cfg.CreateDBFilePath)
		if err != nil {
			log.Fatalln("DB ERROR: No target DB and could not create it because of creating file is broken or not found:")
			log.Fatalln(err.Error())
			return err
		}
		_, err = db.Exec(fmt.Sprintf(string(script), strings.ToLower(cfg.DBName)))
		if err != nil {
			log.Fatalln("DB ERROR: No target DB and could not create it because of creating script execution error:")
			log.Fatalln(err.Error())
			return err
		}
	}
	db.Close()

	// check if Links table exists in DB and has apropriate struture
	exists = false
	query = `
	-- Links should contains two fields: short_id varchar(10) and original_url text
	SELECT EXISTS (
		with short_id_checker as (
			SELECT 
				data_type = 'character varying' as isvarchar, 
				character_maximum_length = $1 as isApropriateLen
			FROM information_schema.columns 
			WHERE table_catalog = $2 and table_name='links' and column_name='short_id'
		),
		original_url as (
			SELECT 
				data_type = 'text' as istext
			FROM information_schema.columns 
			WHERE table_catalog = $3 and table_name='links' and column_name='original_url'
		)
		select 1 from short_id_checker cross join original_url
		where istext = true and isvarchar = true and isApropriateLen = true
	);`

	targetDB, err := sql.Open("postgres", cfg.BuildPostgresURL())
	if err != nil {
		return err
	}
	defer targetDB.Close()
	if err := targetDB.Ping(); err != nil {
		log.Fatalln("DB ERROR: Target DB exists, but could not be reached:")
		log.Fatalln(err.Error())
		return err
	}

	err = targetDB.QueryRow(query, cfg.IDLength, strings.ToLower(cfg.DBName), strings.ToLower(cfg.DBName)).Scan(&exists)
	if err != nil {
		log.Fatalln("DB ERROR: Could not check links table format for some reason:")
		log.Fatalln(err.Error())
		return err
	}

	if !exists {
		// create Links tabel if not exists
		log.Println("Try to initialize Links table...")
		script, err := os.ReadFile(cfg.CreateTableFilePath)
		if err != nil {
			log.Fatalln("DB ERROR: Target DB exists, but not contains Links table. Could not create it because of creating file is broken or not found:")
			log.Fatalln(err.Error())
			return err
		}

		_, err = targetDB.Exec(fmt.Sprintf(string(script), cfg.IDLength))
		if err != nil {
			log.Fatalln("DB ERROR:Target DB exists, but not contains Links table. Could not create it because of creating script execution error:")
			log.Fatalln(err.Error())
			return err
		}
	}
	log.Println("Storage initialized successfully(DB)")
	return nil
}

// in DB case thereis not need for some specific exit ensurance(I think so), so this method needs only for universalization of storage interface
func (s *LinkDB) ServerExitOperations(cfg *config.Config) error {
	return nil
}
