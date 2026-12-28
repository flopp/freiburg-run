package events

import (
	"testing"
	"time"

	"github.com/flopp/freiburg-run/internal/utils"
	"github.com/flopp/go-googlesheetswrapper"
)

func TestLoadSheets_Mock(t *testing.T) {
	// Prepare mock data: map[sheetName][][]string
	mockData := map[string][][]string{
		"Events2020": {
			{"DATE", "ADDED", "NAME", "NAME2", "STATUS", "URL", "DESCRIPTION", "LOCATION", "COORDINATES", "REGISTRATION", "TAGS"},
			{"2020-01-01", "2020-01-01", "Event A", "EventA", "", "http://eventa", "desc", "loc", "1,2", "", "tagA"},
		},
		"Events2021": {
			{"DATE", "ADDED", "NAME", "NAME2", "STATUS", "URL", "DESCRIPTION", "LOCATION", "COORDINATES", "REGISTRATION", "TAGS"},
			{"2021-01-01", "2021-01-01", "Event B", "EventB", "", "http://eventb", "desc", "loc", "1,2", "", "tagB"},
		},
		"Groups": {
			{"DATE", "ADDED", "NAME", "NAME2", "STATUS", "URL", "DESCRIPTION", "LOCATION", "COORDINATES", "REGISTRATION", "TAGS"},
			{"2021-01-01", "2021-01-01", "Group A", "GroupA", "", "http://groupa", "desc", "loc", "1,2", "", "tagA"},
		},
		"Tags": {
			{"TAG", "NAME", "DESCRIPTION", "TYPE"},
			{"tagA", "Tag A", "desc", "typeA"},
			{"tagB", "Tag B", "desc", "typeB"},
		},
		"Series": {
			{"NAME", "DESCRIPTION"},
			{"Serie A", "desc"},
		},
		"Redirects": {
			{"ORIGINAL", "NEW"},
			{"/old-url", "/new-url"},
		},
		"Notifications": {
			{"ID", "START", "END", "CONTENT", "CLASS"},
			{"1", "2021-01-01", "2021-12-31", "Important update", "info"},
		},
	}

	config := utils.Config{}
	today := time.Date(2021, 6, 1, 0, 0, 0, 0, time.UTC)

	sheetsData, err := LoadSheets(config, today, googlesheetswrapper.NewMock(mockData))
	if err != nil {
		t.Fatalf("LoadSheets returned error: %v", err)
	}

	if len(sheetsData.Events) != 2 {
		t.Errorf("Expected 2 events, got %d", len(sheetsData.Events))
	}
	if len(sheetsData.Groups) != 1 {
		t.Errorf("Expected 1 group, got %d", len(sheetsData.Groups))
	}
	if len(sheetsData.Tags) != 2 {
		t.Errorf("Expected 2 tags, got %d", len(sheetsData.Tags))
	}
	if sheetsData.Tags[0].Type != "typeA" || sheetsData.Tags[1].Type != "typeB" {
		t.Errorf("Tag types not loaded correctly: got %q and %q", sheetsData.Tags[0].Type, sheetsData.Tags[1].Type)
	}
	if len(sheetsData.Series) != 1 {
		t.Errorf("Expected 1 series, got %d", len(sheetsData.Series))
	}
	if len(sheetsData.Notifications) != 1 {
		t.Errorf("Expected 1 notification, got %d", len(sheetsData.Notifications))
	}

	// Check Redirects
	if len(sheetsData.Redirects) != 1 {
		t.Errorf("Expected 1 redirect, got %d", len(sheetsData.Redirects))
	}
	if sheetsData.Redirects["/old-url"] != "/new-url" {
		t.Errorf("Redirects mapping incorrect: got %v", sheetsData.Redirects)
	}

	// Check Notifications
	n := sheetsData.Notifications[0]
	if n.Id != 1 || n.Start != "2021-01-01" || n.End != "2021-12-31" || n.Content != "Important update" || n.Class != "info" {
		t.Errorf("Notification mapping incorrect: got %+v", n)
	}
}

func TestFetchEventsValidatesAddedDate(t *testing.T) {
	headers := []string{"DATE", "ADDED", "NAME", "NAME2", "STATUS", "URL", "DESCRIPTION", "LOCATION", "COORDINATES", "REGISTRATION", "TAGS"}
	row := []string{"2027-01-01", "", "Event A", "EventA", "", "http://eventa", "desc", "loc", "1,2", "", "tagA"}
	sheets := map[string][][]string{"Events2027": {headers, row}}

	_, err := fetchEvents(utils.Config{}, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), "event", "Events2027", sheets)
	if err == nil {
		t.Fatal("fetchEvents() returned nil error for missing ADDED date")
	}
}

func TestFetchEventsRejectsInvalidAddedDate(t *testing.T) {
	headers := []string{"DATE", "ADDED", "NAME", "NAME2", "STATUS", "URL", "DESCRIPTION", "LOCATION", "COORDINATES", "REGISTRATION", "TAGS"}
	row := []string{"2027-01-01", "2027-02-30", "Event A", "EventA", "", "http://eventa", "desc", "loc", "1,2", "", "tagA"}
	sheets := map[string][][]string{"Events2027": {headers, row}}

	_, err := fetchEvents(utils.Config{}, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), "event", "Events2027", sheets)
	if err == nil {
		t.Fatal("fetchEvents() returned nil error for invalid ADDED date")
	}
}

func TestFetchEventsAllowsMissingAddedDateBefore2027(t *testing.T) {
	headers := []string{"DATE", "ADDED", "NAME", "NAME2", "STATUS", "URL", "DESCRIPTION", "LOCATION", "COORDINATES", "REGISTRATION", "TAGS"}
	row := []string{"2026-01-01", "", "Event A", "EventA", "", "http://eventa", "desc", "loc", "1,2", "", "tagA"}
	sheets := map[string][][]string{"Events2026": {headers, row}}

	if _, err := fetchEvents(utils.Config{}, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), "event", "Events2026", sheets); err != nil {
		t.Fatalf("fetchEvents() rejected missing ADDED date before 2027: %v", err)
	}
}
