package logger

type LogEvent struct {
	Time    string `json:"time"`
	Status  string `json:"status"`
	Message string `json:"message"`
	JobHash string `json:"job_hash,omitempty"`
}

type StateEvent struct {
	State string `json:"state"`
}
