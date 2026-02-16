package shortIDLogic

import (
	"LinkShortener/DAL/models"
	"LinkShortener/config"
)

type mockStorage struct {
	data map[string]*models.LinksInfo
}

func newMockStorage() *mockStorage {
	return &mockStorage{
		data: make(map[string]*models.LinksInfo),
	}
}

func (m *mockStorage) Add(link *models.LinksInfo) error {
	m.data[link.ShortID] = link
	return nil
}

func (m *mockStorage) GetByShortID(id string) (*models.LinksInfo, bool) {
	link, ok := m.data[id]
	return link, ok
}

func (m *mockStorage) GetByOriginalURL(url string) (*models.LinksInfo, bool) {
	for _, l := range m.data {
		if l.OriginalURL == url {
			return l, true
		}
	}
	return nil, false
}
func (s *mockStorage) ServerExitOperations(cfg *config.Config) error {
	return nil
}
