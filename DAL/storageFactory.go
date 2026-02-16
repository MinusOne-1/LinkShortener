package storageFactory

import (
	"LinkShortener/DAL/DBstorage"
	"LinkShortener/DAL/filestorage"
	"LinkShortener/DAL/models"
	"LinkShortener/config"
	"fmt"
)

func NewStorage(cfg *config.Config) (models.LinkStorageInterface, error) {

	switch cfg.StorageType {

	case "file":
		storage := filestorage.NewFileStorage(cfg)
		return storage, nil

	case "postgres":
		db, err := DBstorage.NewLinkDB(cfg)
		if err != nil {
			return nil, err
		}
		return db, nil

	default:
		return nil, fmt.Errorf("unknown storage type: %s", cfg.StorageType)
	}
}
