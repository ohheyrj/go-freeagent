package trackinggroups

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/internal/testutil"
)

const listPath = "/tracking_groups?page=1&per_page=100"

func TestList(t *testing.T) {
	for _, tc := range []struct {
		opts ListOptions
		path string
	}{
		{ListOptions{}, listPath},
		{ListOptions{OrderBy: "name"}, "/tracking_groups?order_by=name&page=1&per_page=100"},
		{ListOptions{OrderBy: "status"}, "/tracking_groups?order_by=status&page=1&per_page=100"},
		{ListOptions{ReverseOrder: true}, listPath + "&reverse=true"},
		{ListOptions{IncludeHidden: true, OrderBy: "labels_count", ReverseOrder: true}, "/tracking_groups?include_hidden=true&order_by=labels_count&page=1&per_page=100&reverse=true"},
	} {
		c := testutil.MockSingleGET(t, tc.path, `{"tracking_groups":[{"name":"Region","status":"active","labels":[{"name":"North","status":"active"}]}]}`)
		got, err := List(t.Context(), c, tc.opts)
		want := []TrackingGroup{{Name: "Region", Status: StatusActive, Labels: []TrackingGroupLabel{{Name: "North", Status: StatusActive}}}}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("List(%+v) = %+v, %v; want %+v", tc.opts, got, err, want)
		}
	}
}

func TestGetHiddenGroup(t *testing.T) {
	c := testutil.MockSingleGET(t, "/tracking_groups/42", `{"tracking_group":{
		"url":"/tracking_groups/42","name":"Region","status":"hidden",
		"created_at":"2025-01-01T12:00:00Z","updated_at":"2025-02-01T12:00:00Z",
		"labels":[{"url":"/labels/1","name":"West","status":"hidden"},
		          {"url":"/labels/2","name":"East","status":"hidden"}]}}`)
	got, err := Get(t.Context(), c, "42")
	want := TrackingGroup{
		URL: "/tracking_groups/42", Name: "Region", Status: StatusHidden,
		CreatedAt: "2025-01-01T12:00:00Z", UpdatedAt: "2025-02-01T12:00:00Z",
		Labels: []TrackingGroupLabel{
			{URL: "/labels/1", Name: "West", Status: StatusHidden},
			{URL: "/labels/2", Name: "East", Status: StatusHidden},
		},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Get = %+v, %v; want %+v", got, err, want)
	}
}

func TestErrors(t *testing.T) {
	if _, err := List(t.Context(), testutil.NoRequests(t), ListOptions{OrderBy: "label_count"}); err == nil || !strings.Contains(err.Error(), "tracking group order_by") {
		t.Errorf("expected tracking group order_by error, got %v", err)
	}
	testutil.CheckGETErrors(t, func(ctx context.Context, c *freeagent.Client) ([]TrackingGroup, error) {
		return List(ctx, c, ListOptions{})
	}, listPath, "tracking_groups")
	testutil.CheckGETByIDErrors(t, Get, "/tracking_groups", "tracking_group")
}

func TestTrackingGroupID(t *testing.T) {
	got, err := (TrackingGroup{URL: "https://example.test/v2/trackinggroups/42"}).ID()
	if err != nil || got != "42" {
		t.Fatalf("ID = %q, %v", got, err)
	}
	if _, err := (TrackingGroup{}).ID(); err == nil {
		t.Error("accepted missing URL")
	}
}

func TestTrackingGroupLabelID(t *testing.T) {
	got, err := (TrackingGroupLabel{URL: "https://example.test/v2/trackinggroups/42"}).ID()
	if err != nil || got != "42" {
		t.Fatalf("ID = %q, %v", got, err)
	}
	if _, err := (TrackingGroupLabel{}).ID(); err == nil {
		t.Error("accepted missing URL")
	}
}
