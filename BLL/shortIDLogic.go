package shortIDLogic

import (
	"errors"
	"log"
	"math/rand"

	"LinkShortener/DAL/models"
	"LinkShortener/config"
)

type LinkShortenerLogic struct {
	storage models.LinkStorageInterface
	config  *config.Config
}

// constructor
func NewLinkService(stor models.LinkStorageInterface, cfg *config.Config) *LinkShortenerLogic {
	return &LinkShortenerLogic{
		storage: stor,
		config:  cfg,
	}
}

func (s *LinkShortenerLogic) generateUniqueShortID() (string, error) {
	for {
		var id []byte
		for i := 0; i < s.config.IDLength; i++ {
			n := rand.Intn(len(s.config.AllowedSymbols))
			id = append(id, s.config.AllowedSymbols[n])
		}
		if _, exists := s.storage.GetByShortID(string(id)); !exists {
			return string(id), nil
		}
	}
}

func (s *LinkShortenerLogic) GetShortIDByOriginalURL(originalURL string) (string, error) {
	// check if already exists
	existing, found := s.storage.GetByOriginalURL(originalURL)
	if found {
		return existing.ShortID, nil
	}
	newID, err := s.generateUniqueShortID()
	if err != nil {
		log.Println("SHORT ID GENERATION ERROR: ???:", err.Error())
		return "", err
	}
	link, err := models.NewLinksInfo(originalURL, newID)
	if err != nil {
		log.Println("STRUCTURE ERROR: for some reason LinksInfo drop error:", err.Error())
		return "", err
	}
	if err := s.storage.Add(link); err != nil {
		log.Println("DB ERROR: Could not insert new generated short id ans original url into db:", err.Error())
		return "", err
	}
	return newID, nil
}

func (s *LinkShortenerLogic) GetOriginalURLByShortID(shortID string) (string, error) {
	link, found := s.storage.GetByShortID(shortID)
	if !found {
		return "", errors.New("short ID not found")
	}
	return link.OriginalURL, nil
}
