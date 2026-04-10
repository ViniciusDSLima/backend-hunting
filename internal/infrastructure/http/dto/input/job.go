package input

type UpsertJobRequest struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Location    string   `json:"location"`
	Type        string   `json:"type"`
	Status      string   `json:"status"`
	Stages      []string `json:"stages"`
}

type JobSearchQuery struct {
	Q        string `form:"q"`
	Location string `form:"location"`
	Type     string `form:"type"`
	Status   string `form:"status"`
}
