package api

import (
	"encoding/json"
	"net/http"
	"strings"

	shortIDLogic "LinkShortener/BLL"
	"LinkShortener/config"

	"github.com/go-playground/validator/v10"
	"github.com/gorilla/mux"
)

type Handler struct {
	SIDLogic *shortIDLogic.LinkShortenerLogic
	validate *validator.Validate
}

func NewHandler(SIDLogic *shortIDLogic.LinkShortenerLogic, cfg config.Config) *Handler {
	var newHandler = &Handler{SIDLogic: SIDLogic, validate: validator.New()}

	newHandler.validate.RegisterValidation("shortid", func(fl validator.FieldLevel) bool {
		id := fl.Field().String()

		if len(id) != cfg.IDLength {
			return false
		}

		for _, r := range id {
			if !strings.ContainsRune(cfg.AllowedSymbols, r) {
				return false
			}
		}

		return true
	})
	return newHandler
}

// POST_GenerateShorterID godoc
// @Summary Create short URL based on original URL you provid
// @Description Generates a 10-symbol short ID and return it
// @Accept json
// @Produce json
// @Param request body POST_Request true "URL"
// @Success 200 {object} POST_Response
// @Router /api/CreateShorten [post]
func (h *Handler) POST_GenerateShorterID(w http.ResponseWriter, r *http.Request) {
	var req POST_Request

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := h.validate.Struct(req); err != nil {
		http.Error(w, "invalid or missing URL", http.StatusBadRequest)
		return
	}
	shortID, err := h.SIDLogic.GetShortIDByOriginalURL(req.URL)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := POST_Response{ShortID: shortID}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// GET_OriginalURL godoc
// @Summary Return an original URL based on prodided short URL
// @Description Return an original URL based on prodided short URL
// @Produce json
// @Param shortID path string true "Short ID"
// @Success 200 {object} GET_Response
// @Failure 404 {string} string
// @Router /api/GetOriginal/{shortID} [get]
func (h *Handler) GET_OriginalURL(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	req := GET_Request{ShortID: vars["shortID"]}
	if err := h.validate.Struct(req); err != nil {
		http.Error(w, "invalid or missing shortID", http.StatusBadRequest)
		return
	}
	originalURL, err := h.SIDLogic.GetOriginalURLByShortID(req.ShortID)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	resp := GET_Response{OriginalURL: originalURL}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// GET_RedirectOriginalURL godoc
// @Summary Redirect to page by original URL based on shortID
// @Description Redirect to page by original URL based on shortID or show failur message for user
// @Param shortID path string true "Short ID"]
// @Failure 404 {string} string
// @Router /{shortID} [get]
func (h *Handler) GET_RedirectOriginalURL(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	req := GET_Request{ShortID: vars["shortID"]}
	if err := h.validate.Struct(req); err != nil {
		http.Error(w, "invalid or missing shortID", http.StatusBadRequest)
		return
	}
	originalURL, err := h.SIDLogic.GetOriginalURLByShortID(req.ShortID)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	http.Redirect(w, r, originalURL, http.StatusFound)
}
