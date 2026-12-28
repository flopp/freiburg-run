package events

import (
	"bytes"
	"log"
	"strings"
	"testing"

	"github.com/flopp/freiburg-run/internal/utils"
)

func TestCollectEventTagsWarnsForUnknownTag(t *testing.T) {
	tags := map[string]*Tag{"known": CreateTag("known")}
	event := &Event{
		Type:    "event",
		Name:    utils.NewName("Test event"),
		RawTags: []string{"known", "unknown"},
	}

	var output bytes.Buffer
	previousOutput := log.Writer()
	log.SetOutput(&output)
	defer log.SetOutput(previousOutput)

	if err := collectEventTags(tags, []*Event{event}); err != nil {
		t.Fatalf("collectEventTags() returned an error: %v", err)
	}

	if got, want := output.String(), "Event: Test event has unknown tag: unknown"; !strings.Contains(got, want) {
		t.Errorf("collectEventTags() log = %q, want it to contain %q", got, want)
	}
	if got, want := strings.Count(output.String(), "has unknown tag"), 1; got != want {
		t.Errorf("collectEventTags() logged %d unknown-tag warnings, want %d: %q", got, want, output.String())
	}
	if _, found := tags["unknown"]; found {
		t.Error("collectEventTags() created the unknown tag")
	}
	if len(event.Tags) != 1 || event.Tags[0] != tags["known"] {
		t.Errorf("collectEventTags() attached %d tags, want only the known tag", len(event.Tags))
	}
}
