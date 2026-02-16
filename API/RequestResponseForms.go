package api

type POST_Request struct {
	URL string `json:"url" validate:"required,url"`
}

type POST_Response struct {
	ShortID string `json:"short_id"`
}

type GET_Request struct {
	ShortID string `json:"short_id" validate:"required,shortid"`
}

type GET_Response struct {
	OriginalURL string `json:"original_url"`
}
