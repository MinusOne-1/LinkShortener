package shortIDLogic

import (
	"LinkShortener/DAL/models"
	"LinkShortener/config"
	"log"
	"testing"
)

func TestGetShortIDByOriginalURL_Succsess_shortid_exists(t *testing.T) {
	mockStorage := newMockStorage()
	cfg := &config.Config{
		AllowedSymbols: "qwertyuiopasdfghjklzxcvbnmQWERTYUIOPASDFGHJKLZXCVBNM1234567890_",
		IDLength:       10,
	}
	mockStorage.Add(&models.LinksInfo{OriginalURL: "https://pkg.go.dev/database/sql", ShortID: "somMe_Num1_"})
	logic := NewLinkService(mockStorage, cfg)
	res, err := logic.GetShortIDByOriginalURL("https://pkg.go.dev/database/sql")

	if err != nil {
		t.Errorf("expected nil, got error")
	}
	if res != "somMe_Num1_" {
		t.Errorf("expected another short id")
	}
}
func TestGetShortIDByOriginalURL_Succsess_shortid_not_exists(t *testing.T) {
	mockStorage := newMockStorage()
	cfg := &config.Config{
		AllowedSymbols: "qwertyuiopasdfghjklzxcvbnmQWERTYUIOPASDFGHJKLZXCVBNM1234567890_",
		IDLength:       10,
	}
	logic := NewLinkService(mockStorage, cfg)
	res, err := logic.GetShortIDByOriginalURL("https://pkg.go.dev/database/sql")

	if err != nil {
		t.Errorf("expected nil, got error")
	}
	log.Println(res)
}

func TestGetOriginalURL_Succsess(t *testing.T) {
	mockStorage := newMockStorage()
	cfg := &config.Config{
		AllowedSymbols: "qwertyuiopasdfghjklzxcvbnmQWERTYUIOPASDFGHJKLZXCVBNM1234567890_",
		IDLength:       10,
	}
	mockStorage.Add(&models.LinksInfo{OriginalURL: "https://pkg.go.dev/database/sql", ShortID: "somMe_Num1_"})
	logic := NewLinkService(mockStorage, cfg)
	res, err := logic.GetOriginalURLByShortID("somMe_Num1_")

	if err != nil {
		t.Errorf("expected nil, got error")
	}
	if res != "https://pkg.go.dev/database/sql" {
		t.Errorf("expected another link")
	}
}

func TestGetOriginalURL_Fialed_not_found(t *testing.T) {
	mockStorage := newMockStorage()
	cfg := &config.Config{
		AllowedSymbols: "qwertyuiopasdfghjklzxcvbnmQWERTYUIOPASDFGHJKLZXCVBNM1234567890_",
		IDLength:       10,
	}
	logic := NewLinkService(mockStorage, cfg)
	_, err := logic.GetOriginalURLByShortID("unknownid")

	if err == nil || err.Error() != "short ID not found" {
		t.Errorf("expected error, got nil")
	}
}
