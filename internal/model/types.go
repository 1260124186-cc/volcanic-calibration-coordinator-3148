package model

import (
	"errors"
	"time"
)

type RunState string

const (
	RunActive  RunState = "active"
	RunSealed  RunState = "sealed"
	RunAborted RunState = "aborted"
)

type Stage string

const (
	StageOpened    Stage = "opened"
	StageCaptured  Stage = "captured"
	StageQualified Stage = "qualified"
	StageSealed    Stage = "sealed"
)

type RequestCanceled struct{ Cause error }

func (e RequestCanceled) Error() string { return "calibration request canceled: " + e.Cause.Error() }
func (e RequestCanceled) Unwrap() error { return e.Cause }
func IsCanceled(err error) bool         { return errors.Is(err, contextCanceled()) }
func contextCanceled() error            { return errors.New("context canceled") }

type Sample struct {
	Channel    string    `json:"channel"`
	Reading    float64   `json:"reading"`
	CapturedAt time.Time `json:"captured_at"`
	Accepted   bool      `json:"accepted"`
	Note       string    `json:"note"`
}
type CalibrationRun struct {
	ID        string    `json:"id"`
	Station   string    `json:"station"`
	Profile   string    `json:"profile"`
	State     RunState  `json:"state"`
	Stage     Stage     `json:"stage"`
	Samples   []Sample  `json:"samples"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Summary   Summary   `json:"summary"`
}
type Summary struct {
	Total    int     `json:"total"`
	Accepted int     `json:"accepted"`
	Mean     float64 `json:"mean"`
	Ready    bool    `json:"ready"`
}
type Event struct {
	RunID   string    `json:"run_id"`
	Stage   Stage     `json:"stage"`
	Message string    `json:"message"`
	At      time.Time `json:"at"`
}
