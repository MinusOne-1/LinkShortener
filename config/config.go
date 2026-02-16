package config

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	StorageType string
	FilePath    string

	DBHost              string
	DBPort              string
	DBUser              string
	DBPassword          string
	DBName              string
	CreateDBFilePath    string
	CreateTableFilePath string

	AllowedSymbols string
	IDLength       int
}

func (c *Config) BuildPostgresURL() string {

	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.DBUser, c.DBPassword),
		Host:   fmt.Sprintf("%s:%s", c.DBHost, c.DBPort),
		Path:   strings.ToLower(c.DBName),
	}

	q := u.Query()
	q.Set("sslmode", "disable")
	u.RawQuery = q.Encode()
	log.Println("Postgre DB url:", u.String())
	return u.String()
}

// load .env file
func LoadConfig(storageType string) *Config {

	err := godotenv.Load()
	if err != nil {
		log.Println(".env file not found, using system environment")
	}

	idLength, _ := strconv.Atoi(os.Getenv("ID_LENGTH"))

	log.Println("Config loaded from Environment")
	return &Config{
		Port:        os.Getenv("PORT"),
		StorageType: storageType,
		FilePath:    os.Getenv("FILE_PATH"),

		DBHost:              os.Getenv("DB_HOST"),
		DBPort:              os.Getenv("DB_PORT"),
		DBUser:              os.Getenv("DB_USER"),
		DBPassword:          os.Getenv("DB_PASSWORD"),
		DBName:              os.Getenv("DB_NAME"),
		CreateDBFilePath:    os.Getenv("CREATE_DB_FILEPATH"),
		CreateTableFilePath: os.Getenv("CREATE_TABLE_FILEPATH"),

		AllowedSymbols: os.Getenv("ALLOWED_SYMBOLS"),
		IDLength:       idLength,
	}
}
