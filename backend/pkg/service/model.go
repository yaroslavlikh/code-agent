package service

type UpdateRequest struct {
	Request_id  string `json:"request_id"`
	Action      string `json:"action"`
	Path        string `json:"path"`
	Old_content string `json:"old_content"`
	New_content string `json:"content"`
	Explanation string `json:"explanation"`
}

type UpdateResponce struct {
	Request_id   string `json:"request_id"`
	Status       string `json:"status"`
	Preview_type string `json:"preview_type"`
	Path         string `json:"path"`
	Old_content  string `json:"old_content"`
	New_content  string `json:"content"`
	Message      string `json:"message"`
}

type ResultResponce struct {
	Request_id   string `json:"request_id"`
	Status       string `json:"status"`
	Preview_type string `json:"preview_type"`
	Path         string `json:"path"`
	Old_content  string `json:"old_content"`
	New_content  string `json:"content"`
	Message      string `json:"message"`
}

type ResultConfirmResponce struct {
	Request_id string `json:"request_id"`
	Status     string `json:"status"`
}
