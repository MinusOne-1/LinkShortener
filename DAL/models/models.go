package models

import (
	"LinkShortener/config"
	"errors"
)

// stores pair of original url and it's shorter id
type LinksInfo struct {
	OriginalURL string `json:"original_url"`
	ShortID     string `json:"short_id"`
}

// constructor
func NewLinksInfo(originalURL string, shortID string) (*LinksInfo, error) {
	if len(shortID) != 10 {
		return nil, errors.New("ValidationError: shortID must contain exactly 10 symbols")
	}

	return &LinksInfo{
		OriginalURL: originalURL,
		ShortID:     shortID,
	}, nil
}

func (l *LinksInfo) Equals(url string) bool {
	return l.OriginalURL == url
}

// interface for storages
type LinkStorageInterface interface {
	Add(link *LinksInfo) error
	GetByShortID(shortID string) (*LinksInfo, bool)
	GetByOriginalURL(originalURL string) (*LinksInfo, bool)
	ServerExitOperations(cfg *config.Config) error
}
