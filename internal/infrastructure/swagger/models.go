package swagger

type Envelope struct {
	Data  any `json:"data"`
	Error any `json:"error"`
}

type ErrorEnvelope struct {
	Data  any       `json:"data"`
	Error ErrorBody `json:"error"`
}

type ErrorBody struct {
	Code    string `json:"code" example:"validation_error"`
	Message string `json:"message" example:"invalid payload"`
}

type HealthResponse struct {
	Status string `json:"status" example:"ok"`
}
