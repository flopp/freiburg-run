package events

import (
	"crypto/sha256"
	"fmt"
	"html/template"
	"log"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/flopp/freiburg-run/internal/utils"
	"github.com/google/uuid"
)

type EventMeta struct {
	Current      bool
	BaseName     utils.Name
	YearName     string
	Siblings     []*Event
	Prev         *Event
	Next         *Event
	UpcomingNear []*Event
}

type Event struct {
	Type             string
	Name             utils.Name
	NameOld          utils.Name
	Time             utils.TimeRange
	Old              bool
	Added            string
	Status           string
	Cancelled        bool
	Obsolete         bool
	Location         Location
	Details          template.HTML
	Details2         template.HTML
	MainLink         *utils.Link
	RegistrationLink *utils.Link
	RawTags          []string
	Tags             []*Tag
	Distances        []float64
	RawSeries        []string
	Series           []*Serie
	Links            []*utils.Link
	Calendar         string
	CalendarDataICS  string
	CalendarGoogle   string
	Meta             EventMeta
}

func (event Event) GetUUID() (uuid.UUID, error) {
	if event.IsSeparator() {
		return uuid.UUID{}, fmt.Errorf("cannot create UUID for separator")
	}

	hash := sha256.New()
	slug := event.Slug()
	hash.Write([]byte(slug))
	hashId := hash.Sum(nil)
	uid, err := uuid.FromBytes(hashId[:16])
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("create UUID: %w", err)
	}

	return uid, nil
}

func (event Event) GenerateDescription() string {
	min := 110
	max := 160

	var description string

	location := ""
	if event.Location.NameNoFlag() != "" {
		location = fmt.Sprintf(" in '%s'", event.Location.NameNoFlag())
	}

	time := ""
	if event.Time.Original != "" {
		if event.Time.Original == "Verschiedene Termine" {
			time = ", verschiedene Termine"
		} else {
			time = fmt.Sprintf(" am %s", event.Time.Original)
		}
	}

	switch event.Type {
	case "event":
		if event.IsBikeEvent() {
			description = fmt.Sprintf("Informationen zur Radveranstaltung '%s' %s %s", event.Name.Orig, location, time)
		} else {
			description = fmt.Sprintf("Informationen zur Laufveranstaltung '%s' %s %s", event.Name.Orig, location, time)
		}
	case "group":
		description = fmt.Sprintf("Informationen zur Laufgruppe / zum Lauftreff '%s' %s %s", event.Name.Orig, location, time)
	}

	if len(description) >= min {
		return description
	}

	for i, tag := range event.Tags {
		if len(description) >= max {
			break
		}
		if i == 0 {
			description += "; "
		} else {
			description += ", "
		}
		description += tag.Name.Orig
	}

	return description
}

func (event Event) IsSeparator() bool {
	return event.Type == ""
}

func NonSeparators(events []*Event) int {
	count := 0
	for _, e := range events {
		if !e.IsSeparator() {
			count += 1
		}
	}
	return count
}

func createSeparatorEvent(t time.Time) *Event {
	label := fmt.Sprintf("%s %d", utils.MonthStr(t.Month()), t.Year())

	return &Event{
		"",
		utils.NewName(label),
		utils.NewName(""),
		utils.TimeRange{},
		false,
		"",
		"",
		false,
		false,
		Location{},
		"",
		"",
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		"",
		"",
		"",
		EventMeta{},
	}
}

func (event *Event) slug(ext string) string {
	t := event.Type
	sanitized := event.Name.Sanitized

	if !event.Time.IsZero() {
		return fmt.Sprintf("%s/%d-%s.%s", t, event.Time.Year(), sanitized, ext)
	}

	return fmt.Sprintf("%s/%s.%s", t, sanitized, ext)
}

func (event *Event) SlugOld() string {
	if event.NameOld.Orig == "" {
		return ""
	}

	t := event.Type
	if strings.Contains(event.NameOld.Orig, "parkrun") {
		t = "event"
	}

	sanitized := event.NameOld.Sanitized
	if !event.Time.IsZero() {
		return fmt.Sprintf("%s/%d-%s.html", t, event.Time.Year(), sanitized)
	}
	return fmt.Sprintf("%s/%s.html", t, sanitized)
}

func (event *Event) SlugFile() string {
	if event.Meta.BaseName.Sanitized != "" && event.Meta.Current {
		return fmt.Sprintf("%s/%s/index.html", event.Type, event.Meta.BaseName.Sanitized)
	}
	return event.slug("html")
}

func (event *Event) Slug() string {
	if event.Meta.BaseName.Sanitized != "" && event.Meta.Current {
		return fmt.Sprintf("%s/%s/", event.Type, event.Meta.BaseName.Sanitized)
	}
	return event.slug("html")
}

func (event *Event) SlugNoBase() string {
	return event.slug("html")
}

func (event *Event) computeYearName() string {
	// this is not a repeated event -> return original name
	if event.Meta.BaseName.Sanitized == "" {
		return event.Name.Orig
	}

	// we don't have a year -> return original name
	year := event.Time.Year()
	if year == 0 {
		return event.Name.Orig
	}

	// name already has the year -> return name
	yearStr := fmt.Sprintf("%d", year)
	if strings.Contains(event.Name.Orig, yearStr) {
		return event.Name.Orig
	}

	// event is not a repeated "once a year" event -> return original name
	years := make(map[int]struct{})
	onceAYear := true
	for _, e := range event.Meta.Siblings {
		y := e.Time.Year()
		if _, exists := years[y]; exists {
			onceAYear = false
			break
		}
		years[y] = struct{}{}
	}
	if !onceAYear {
		return event.Name.Orig
	}

	// append the year to the original name for repeated "once a year" events
	return fmt.Sprintf("%s %d", event.Name.Orig, year)
}

func (event *Event) YearName() string {
	return event.Meta.YearName
}

// PopulateYearNames computes and sets YearName for all events in the list.
// Must be called after FindSiblings, as the computation depends on event.Meta.Siblings.
func PopulateYearNames(eventList []*Event) {
	for _, event := range eventList {
		event.Meta.YearName = event.computeYearName()
	}
}

func (event *Event) WatchlistID() string {
	return event.SlugNoBase()
}

func (event *Event) TimeFromYMD() string {
	if event.Time.From.IsZero() {
		return ""
	}
	return event.Time.From.Format("2006-01-02")
}

func (event *Event) TimeToYMD() string {
	if event.Time.To.IsZero() {
		return ""
	}
	return event.Time.To.Format("2006-01-02")
}

// StartDateISO returns the event start date in ISO 8601 format for schema.org
 func (event *Event) StartDateISO() string {
	if event.Time.From.IsZero() {
		return ""
	}
	return event.Time.From.Format("2006-01-02")
}

// EndDateISO returns the event end date in ISO 8601 format for schema.org
// Returns empty string if end date is same as start date or zero
func (event *Event) EndDateISO() string {
	if event.Time.To.IsZero() || event.Time.From.Equal(event.Time.To) {
		return ""
	}
	return event.Time.To.Format("2006-01-02")
}

// LocationCountryCode returns the ISO country code for the event location
func (event *Event) LocationCountryCode() string {
	if event.Location.IsFrance() {
		return "FR"
	}
	if event.Location.IsSwitzerland() {
		return "CH"
	}
	return "DE"
}

func (event Event) Lastmod() (time.Time, error) {
	if strings.TrimSpace(event.Added) != "" {
		lastmod, err := utils.ParseDate(strings.TrimSpace(event.Added))
		if err != nil {
			return time.Time{}, fmt.Errorf("invalid added date for event %q: %w", event.Name.Orig, err)
		}
		return lastmod, nil
	}
	return event.Time.From, nil
}

// AddedFormatted returns the "Added" date formatted for display (DD.MM.YYYY),
// or an empty string if no Added date is set.
func (event Event) AddedFormatted() string {
	added := strings.TrimSpace(event.Added)
	if added == "" {
		return ""
	}
	d, err := utils.ParseDate(added)
	if err != nil {
		return ""
	}
	return d.Format("02.01.2006")
}

func (event *Event) CalendarSlug() string {
	return event.slug("ics")
}

func (event *Event) LinkTitle() string {
	switch event.Type {
	case "event":
		if event.MainLink.IsEmail() {
			return "Mail an Veranstalter"
		}
		return "Zur Webseite der Veranstaltung"
	case "group":
		if event.MainLink.IsEmail() {
			return "Mail an Organisator"
		}
		return "Zur Webseite des Lauftreffs"
	default:
		return "Zur Webseite der Veranstaltung"
	}
}

func (event *Event) NiceType() string {
	if event.Old {
		return "vergangene Veranstaltung"
	}
	switch event.Type {
	case "event":
		return "Veranstaltung"
	case "group":
		return "Lauftreff"
	default:
		return "Veranstaltung"
	}
}

func (event *Event) TagImages() []string {
	images := make([]string, 0)
	for _, tag := range event.Tags {
		if tag.Name.Sanitized == "orientierungslauf" {
			images = append(images, "orienteering")
		}
		if tag.Name.Sanitized == "bike" {
			images = append(images, "bike")
		}
	}
	if event.Location.IsFrance() {
		images = append(images, "fr")
	} else if event.Location.IsSwitzerland() {
		images = append(images, "ch")
	}
	return images
}

func (event *Event) IsBikeEvent() bool {
	for _, tag := range event.Tags {
		if tag.Name.Sanitized == "bike" {
			return true
		}
	}
	return false
}

func SplitEvents(eventList []*Event) ([]*Event, []*Event) {
	futureEvents := make([]*Event, 0)
	pastEvents := make([]*Event, 0)

	for _, event := range eventList {
		if event.Old {
			pastEvents = append(pastEvents, event)
		} else {
			futureEvents = append(futureEvents, event)
		}
	}
	return futureEvents, pastEvents
}

func SplitObsolete(eventList []*Event) ([]*Event, []*Event) {
	currentEvents := make([]*Event, 0)
	obsoleteEvents := make([]*Event, 0)

	for _, event := range eventList {
		if event.Obsolete {
			obsoleteEvents = append(obsoleteEvents, event)
		} else {
			currentEvents = append(currentEvents, event)
		}
	}
	return currentEvents, obsoleteEvents
}

func AddMonthSeparators(eventList []*Event, today time.Time) []*Event {
	result := make([]*Event, 0, len(eventList))
	var last time.Time

	for _, event := range eventList {
		d := event.Time.From
		if event.Time.From.IsZero() {
			// no label
		} else if last.IsZero() {
			// initial label
			if d.Before(today) {
				last = today
			} else {
				last = d
			}
			result = append(result, createSeparatorEvent(last))
		} else if d.After(last) {
			if last.Year() == d.Year() && last.Month() == d.Month() {
				// no new month label
			} else {
				for last.Year() != d.Year() || last.Month() != d.Month() {
					if last.Month() == time.December {
						last = time.Date(last.Year()+1, time.January, 1, 0, 0, 0, 0, last.Location())
					} else {
						last = time.Date(last.Year(), last.Month()+1, 1, 0, 0, 0, 0, last.Location())
					}
					result = append(result, createSeparatorEvent(last))
				}
			}
		}

		result = append(result, event)
	}
	return result
}

func AddMonthSeparatorsDescending(eventList []*Event) []*Event {
	result := make([]*Event, 0, len(eventList))
	var last time.Time

	for _, event := range eventList {
		d := event.Time.From
		if event.Time.From.IsZero() {
			// no label
		} else if last.IsZero() {
			// initial label
			last = d
			result = append(result, createSeparatorEvent(last))
		} else if d.Before(last) {
			if last.Year() == d.Year() && last.Month() == d.Month() {
				// no new month label
			} else {
				for last.Year() != d.Year() || last.Month() != d.Month() {
					if last.Month() == time.January {
						last = time.Date(last.Year()-1, time.December, 1, 0, 0, 0, 0, last.Location())
					} else {
						last = time.Date(last.Year(), last.Month()-1, 1, 0, 0, 0, 0, last.Location())
					}
					result = append(result, createSeparatorEvent(last))
				}
			}
		}

		result = append(result, event)
	}
	return result
}

func ChangeRegistrationLinks(events []*Event) {
	regSitesWithResults := []string{"raceresult.com", "sporkrono.fr", "racepedia.de", "xivado.com"}
	for _, event := range events {
		if event.RegistrationLink != nil {
			for _, regSite := range regSitesWithResults {
				if strings.Contains(event.RegistrationLink.Url, regSite) {
					event.RegistrationLink.Name = "Anmeldung / Ergebnisse"
					break
				}
			}
		}
	}
}

func Reverse(s []*Event) []*Event {
	a := make([]*Event, len(s))
	copy(a, s)

	for i := len(a)/2 - 1; i >= 0; i-- {
		opp := len(a) - 1 - i
		a[i], a[opp] = a[opp], a[i]
	}

	return a
}

func ValidateDateOrder(events []*Event) {
	var lastDate utils.TimeRange
	for _, event := range events {
		if !lastDate.IsZero() {
			if event.Time.From.IsZero() {
				log.Printf("event '%s' has no date", event.Name.Orig)
				return
			}
			if event.Time.From.Before(lastDate.From) {
				log.Printf("event '%s' has date '%s' before date of previous event '%s'", event.Name.Orig, event.Time.Formatted, lastDate.Formatted)
				return
			}
		}

		lastDate = event.Time
	}
}

func ValidateNameOrder(eventList []*Event) {
	var last *Event = nil

	for _, event := range eventList {
		if last == nil {
			last = event
			continue
		}

		if !(last.Name.Sanitized < event.Name.Sanitized) {
			log.Printf("bad order: %s ... %s\n", last.Name.Sanitized, event.Name.Sanitized)
		}

		last = event
	}
}

func FindPrevNextEvents(eventList []*Event) {
	for _, event := range eventList {
		var prev *Event = nil
		for _, event2 := range eventList {
			if event2 == event {
				break
			}

			if utils.IsSimilarName(event2.Name.Sanitized, event.Name.Sanitized) {
				prev = event2
			}
		}

		if prev != nil {
			prev.Meta.Next = event
			event.Meta.Prev = prev
		}
	}
}

func FindSiblings(eventList []*Event, today time.Time) {
	collected := make(map[*Event]struct{})

	for i, startEvent := range eventList {
		if _, found := collected[startEvent]; found {
			continue
		}
		if startEvent.Meta.BaseName.Sanitized == "" {
			continue
		}

		siblings := make([]*Event, 0)
		for j := i; j < len(eventList); j++ {
			event := eventList[j]
			if _, found := collected[event]; found {
				continue
			}
			if event.Meta.BaseName.Sanitized != startEvent.Meta.BaseName.Sanitized {
				continue
			}
			collected[event] = struct{}{}
			siblings = append(siblings, event)
		}

		// reverse siblings to have the most recent first
		for i, j := 0, len(siblings)-1; i < j; i, j = i+1, j-1 {
			siblings[i], siblings[j] = siblings[j], siblings[i]
		}

		for _, event := range siblings {
			event.Meta.Siblings = siblings
			event.Meta.Current = false
		}

		limitBefore := today.AddDate(0, 0, -7)
		var current *Event
		for _, sibling := range siblings {
			if current == nil {
				current = sibling
			} else if sibling.Time.Before(limitBefore) {
				break
			} else {
				current = sibling
			}
		}
		current.Meta.Current = true
	}
}

func FindUpcomingNearEvents(eventList []*Event, upcomingEvents []*Event, maxDistanceKM float64, count int) {
	for _, event := range eventList {
		if !event.Location.HasGeo() {
			continue
		}
		event.Meta.UpcomingNear = make([]*Event, 0, count)
		for _, candidate := range upcomingEvents {
			if candidate == event || candidate.Cancelled || !candidate.Location.HasGeo() {
				continue
			}
			if distanceKM, _ := utils.DistanceBearing(event.Location.Lat, event.Location.Lon, candidate.Location.Lat, candidate.Location.Lon); distanceKM > maxDistanceKM {
				continue
			}
			event.Meta.UpcomingNear = append(event.Meta.UpcomingNear, candidate)
			if len(event.Meta.UpcomingNear) >= count {
				break
			}
		}
	}
}

func similar(x, y, factor float64) bool {
	return x >= y*(1-factor) && x <= y*(1+factor)
}

func (event *Event) DetectDistances() {
	event.Distances = utils.DetectDistances(string(event.Details))

	re := regexp.MustCompile(`(?i)(\d+[.,]?\d*)\s*km`)
	// also check event.Tags, e.g. for "5km", "10km", "50km", "100km", "Marathon" or "Halbmarathon"
	for _, tag := range event.Tags {
		d := -1.0
		// extract distance from tag using regexp
		if matches := re.FindStringSubmatch(tag.Name.Sanitized); len(matches) > 1 {
			distanceStr := strings.Replace(matches[1], ",", ".", 1)
			distance, err := strconv.ParseFloat(distanceStr, 64)
			if err == nil {
				d = distance
			}
		} else {
			switch tag.Name.Sanitized {
			case "marathon":
				d = 42.195
			case "halbmarathon":
				d = 21.0975
			}
		}
		if d > 0 {
			// check if a similar value is already in the slice
			found := false
			for _, existing := range event.Distances {
				if similar(existing, d, 0.1) {
					found = true
					break
				}
			}
			if !found {
				event.Distances = append(event.Distances, d)
			}
		}
	}

	// sort distances in descending order
	sort.Slice(event.Distances, func(i, j int) bool {
		return event.Distances[i] > event.Distances[j]
	})
}
