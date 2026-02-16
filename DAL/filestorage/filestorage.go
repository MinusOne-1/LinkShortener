package filestorage

import (
	"LinkShortener/DAL/models"
	"LinkShortener/config"
	"encoding/json"
	"log"
	"os"
	"sync"
)

// stores and operates with data as an analog for db
type FileStorage struct {
	mu    sync.RWMutex
	links map[string]*models.LinksInfo // key = ShortID
}

// constructor
func NewFileStorage(cfg *config.Config) *FileStorage {
	newFileStorage := &FileStorage{
		links: make(map[string]*models.LinksInfo),
	}
	if err := newFileStorage.LoadAll(cfg.FilePath); err != nil {
		log.Println("File Storage Warning: No existing file found, starting new file")
	}
	log.Println("Storage initialized successfully(File)")
	return newFileStorage
}

// adds a new pair of original url and short id into the storage
// no checks or validation because I think they should be on the buisnes logic layer
func (s *FileStorage) Add(link *models.LinksInfo) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.links[link.ShortID] = link
	return nil
}

// returns original url info based on id
func (s *FileStorage) GetByShortID(shortID string) (*models.LinksInfo, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	link, ok := s.links[shortID]
	return link, ok
}

// returns short id if original url already has one
func (s *FileStorage) GetByOriginalURL(originalURL string) (*models.LinksInfo, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, link := range s.links {
		if link.Equals(originalURL) {
			return link, true
		}
	}
	return nil, false
}

// writes all stored links to a JSON file
func (s *FileStorage) SaveAll(filename string) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	return encoder.Encode(s.links)
}

// reads links from JSON file into the storage
func (s *FileStorage) LoadAll(filename string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)

	loadedLinks := make(map[string]*models.LinksInfo)
	if err := decoder.Decode(&loadedLinks); err != nil {
		return err
	}

	s.links = loadedLinks
	return nil
}

// filestorage needs this to write all files only on program exit
func (s *FileStorage) ServerExitOperations(cfg *config.Config) error {
	if err := s.SaveAll(cfg.FilePath); err != nil {
		return err
	}
	log.Println("Data successfully saved")
	return nil
}
