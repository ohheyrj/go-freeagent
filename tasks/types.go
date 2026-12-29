package tasks

import (
	"encoding/json"

	"github.com/ohheyrj/go-freeagent/internal/validate"
)

// Task describes a FreeAgent task. BillingRate and BillingPeriod are only
// available to users with Contacts & Projects permission.
type Task struct {
	URL           string        `json:"url"`
	Name          string        `json:"name"`
	Status        string        `json:"status"`
	ProjectURL    string        `json:"project"`
	Currency      string        `json:"currency"`
	IsBillable    bool          `json:"is_billable"`
	BillingRate   json.Number   `json:"billing_rate,omitempty"`
	BillingPeriod BillingPeriod `json:"billing_period,omitempty"`
	IsDeletable   bool          `json:"is_deletable"`
	CreatedAt     string        `json:"created_at"`
	UpdatedAt     string        `json:"updated_at"`
}

// ID extracts the internal numeric ID from the task's URL without an HTTP request.
func (t Task) ID() (string, error) {
	return validate.IDFromURL("task", t.URL)
}

// Status specifies the state of a task on creation or update.
type Status string

const (
	StatusActive    Status = "Active"
	StatusCompleted Status = "Completed"
	StatusHidden    Status = "Hidden"
)

// BillingPeriod specifies the unit of the task's billing rate.
type BillingPeriod string

const (
	BillingHour BillingPeriod = "hour"
	BillingDay  BillingPeriod = "day"
)

// CreateOptions describes a new task. Only Name is required.
type CreateOptions struct {
	Name          string        `json:"name"`
	Status        Status        `json:"status,omitempty"`
	IsBillable    *bool         `json:"is_billable,omitempty"`
	BillingRate   json.Number   `json:"billing_rate,omitempty"`
	BillingPeriod BillingPeriod `json:"billing_period,omitempty"`
}

// UpdateOptions changes at least one task field. Nil fields are unchanged.
// Use non-nil pointers to send false or a zero billing rate.
type UpdateOptions struct {
	Name          *string        `json:"name,omitempty"`
	Status        *Status        `json:"status,omitempty"`
	IsBillable    *bool          `json:"is_billable,omitempty"`
	BillingRate   *json.Number   `json:"billing_rate,omitempty"`
	BillingPeriod *BillingPeriod `json:"billing_period,omitempty"`
}
