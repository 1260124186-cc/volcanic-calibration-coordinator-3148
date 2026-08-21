package model

type OpenRunRequest struct {
	Station string `json:"station"`
	Profile string `json:"profile"`
}

type SubmitSampleRequest struct {
	Channel string  `json:"channel"`
	Reading float64 `json:"reading"`
}

type OpenRunResponse struct {
	ID    string   `json:"id"`
	State RunState `json:"state"`
	Stage Stage    `json:"stage"`
}

type SampleResponse struct {
	ID       string `json:"id"`
	Accepted bool   `json:"accepted"`
	Stage    Stage  `json:"stage"`
	Note     string `json:"note"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
