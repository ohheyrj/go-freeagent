package trackinggroups

import "github.com/ohheyrj/go-freeagent/internal/validate"

// Status describes the visibility of a tracking group or label.
type Status string

const (
	StatusActive Status = "active"
	StatusHidden Status = "hidden"
)

// TrackingGroup contains its labels in creation order, regardless of group sorting.
type TrackingGroup struct {
	URL       string               `json:"url"`
	Name      string               `json:"name"`
	Status    Status               `json:"status"`
	Labels    []TrackingGroupLabel `json:"labels"`
	CreatedAt string               `json:"created_at"`
	UpdatedAt string               `json:"updated_at"`
}

// ID extracts the numeric ID from the tracking group's URL without an HTTP request.
func (t TrackingGroup) ID() (string, error) {
	return validate.IDFromURL("tracking group", t.URL)
}

// TrackingGroupLabel is hidden if either the label or its group is hidden.
type TrackingGroupLabel struct {
	URL    string `json:"url"`
	Name   string `json:"name"`
	Status Status `json:"status"`
}

// ID extracts the numeric ID from the tracking group label's URL without an HTTP request.
func (t TrackingGroupLabel) ID() (string, error) {
	return validate.IDFromURL("tracking group label", t.URL)
}

// ListOptions controls which groups and labels to return and how to order groups.
type ListOptions struct {
	// IncludeHidden includes both hidden groups and hidden labels.
	IncludeHidden bool
	// OrderBy accepts name (default), status or labels_count.
	OrderBy string
	// ReverseOrder reverses the group order, not the labels within each group.
	ReverseOrder bool
}
