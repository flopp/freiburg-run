package events

import (
	"fmt"
	"html/template"

	"github.com/flopp/freiburg-run/internal/utils"
)

type Tag struct {
	Name        utils.Name
	Type        string
	Description template.HTML
	Events      []*Event
	EventsOld   []*Event
	Groups      []*Event
}

func CreateTag(name string) *Tag {
	return &Tag{utils.NewName(name), "", "", make([]*Event, 0), make([]*Event, 0), make([]*Event, 0)}
}

func (tag *Tag) Slug() string {
	return fmt.Sprintf("tag/%s.html", tag.Name.Sanitized)
}

func (tag *Tag) SlugArchive() string {
	return fmt.Sprintf("tag/%s-archiv.html", tag.Name.Sanitized)
}

func (tag *Tag) NumEvents() int {
	return NonSeparators(tag.Events)
}

func (tag *Tag) NumOldEvents() int {
	return NonSeparators(tag.EventsOld)
}

func (tag *Tag) NumGroups() int {
	return NonSeparators(tag.Groups)
}

func GetTag(tags map[string]*Tag, name string) (*Tag, bool) {
	if tag, found := tags[name]; found {
		return tag, true
	}
	tag := CreateTag(name)
	tags[name] = tag
	return tag, false
}
