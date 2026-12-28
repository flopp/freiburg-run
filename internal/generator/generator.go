package generator

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/flopp/freiburg-run/internal/events"
	"github.com/flopp/freiburg-run/internal/resources"
	"github.com/flopp/freiburg-run/internal/utils"
)

type CommonData struct {
	Config                   utils.Config
	Timestamp                string
	TimestampFull            string
	BaseUrl                  string
	BasePath                 string
	Data                     *events.Data
	JsFiles                  []string
	CssFiles                 []string
	UmamiScript              string
	NotificationMessagesJSON string
}

type TemplateData struct {
	CommonData
	Title       string
	Description string
	Nav         string
	Canonical   string
	SlugOther   string
	Breadcrumbs utils.Breadcrumbs
	Main        string
	HasFilter   bool
}

type TagGroup struct {
	Type  string
	Title string
	Tags  []*events.Tag
}

var tagTypeOrder = []struct {
	typeName string
	title    string
}{
	{"type", "Veranstaltungstypen"},
	{"location", "Orte"},
	{"brand", "Marken/Firmen"},
}

func (t TemplateData) TagGroups() []TagGroup {
	if t.Data == nil {
		return nil
	}

	tagsByType := make(map[string][]*events.Tag)
	for _, tag := range t.Data.Tags {
		tagsByType[tag.Type] = append(tagsByType[tag.Type], tag)
	}

	groups := make([]TagGroup, 0, len(tagTypeOrder)+1)
	knownTypes := make(map[string]struct{}, len(tagTypeOrder))
	for _, group := range tagTypeOrder {
		knownTypes[group.typeName] = struct{}{}
		tags := tagsByType[group.typeName]
		if len(tags) == 0 {
			continue
		}
		groups = append(groups, TagGroup{
			Type:  group.typeName,
			Title: group.title,
			Tags:  tags,
		})
	}

	other := make([]*events.Tag, 0)
	for _, tag := range t.Data.Tags {
		if _, known := knownTypes[tag.Type]; !known {
			other = append(other, tag)
		}
	}
	if len(other) > 0 {
		groups = append(groups, TagGroup{Title: "Sonstiges", Tags: other})
	}
	return groups
}

func (t *TemplateData) SetNameLink(name, link string, baseBreakcrumbs utils.Breadcrumbs, baseUrl utils.Url) {
	t.Title = name
	t.Canonical = baseUrl.Join(link)
	t.Breadcrumbs = baseBreakcrumbs.Push(utils.CreateLink(name, "/"+link))
}

func (t TemplateData) Image() string {
	return t.Config.BaseUrl().Join("images/512.png")
}

func (t TemplateData) NiceTitle() string {
	return t.Title
}

func (t TemplateData) CountEvents() int {
	count := 0
	for _, event := range t.Data.Events {
		if !event.IsSeparator() {
			count += 1
		}
	}
	return count
}

type OldEventsTemplateData struct {
	TemplateData
	Year   string
	Years  []*utils.Link
	Events []*events.Event
}

type EventTemplateData struct {
	TemplateData
	Event *events.Event
}

func (d EventTemplateData) NiceTitle() string {
	if d.Event.Type != "event" {
		return d.Title
	}

	if d.Event.Time.IsZero() {
		return d.Title
	}

	yearS := fmt.Sprintf("%d", d.Event.Time.Year())
	if strings.Contains(d.Title, yearS) {
		return d.Title
	}

	return fmt.Sprintf("%s %s", d.Title, yearS)
}

type TagTemplateData struct {
	TemplateData
	Tag *events.Tag
}

func (d TagTemplateData) NiceTitle() string {
	return d.Title
}

type SerieTemplateData struct {
	TemplateData
	Serie *events.Serie
}

func (d SerieTemplateData) NiceTitle() string {
	return d.Title
}

type EmbedListTemplateData struct {
	TemplateData
	Events []*events.Event
}

type SitemapTemplateData struct {
	TemplateData
	Categories []utils.SitemapCategory
}

func (d SitemapTemplateData) NiceTitle() string {
	return d.Title
}

func createHtaccess(config utils.Config, data events.Data, outDir utils.Path) error {
	if err := utils.MakeDir(outDir.String()); err != nil {
		return err
	}

	fileName := outDir.Join(".htaccess")

	destination, err := os.Create(fileName)
	if err != nil {
		return err
	}
	defer destination.Close()

	var writeErr error
	writeString := func(s string) {
		if writeErr != nil {
			return
		}
		_, writeErr = destination.WriteString(s)
	}

	// redirect www to non-www
	writeString("RewriteEngine On\n")
	writeString("RewriteCond %{HTTP_HOST} !^" + config.Website.Domain + "$ [NC]\n")
	writeString("RewriteRule ^(.*)$ https://" + config.Website.Domain + "/$1 [L,R=301]\n")

	writeString("ErrorDocument 404 /404.html\n")

	writeString("\n# redirects from Google Sheets\n")
	for original, new := range data.Redirects {
		writeString(fmt.Sprintf("Redirect %s %s\n", original, new))
	}

	writeString("\n# redirect renamed items\n")
	for _, e := range data.Events {
		slug := e.Slug()
		if old := e.SlugOld(); old != "" {
			writeString(fmt.Sprintf("Redirect /%s /%s\n", old, slug))
		}
		if slugNoBase := e.SlugNoBase(); slugNoBase != slug {
			writeString(fmt.Sprintf("Redirect /%s /%s\n", slugNoBase, slug))
		}
	}
	for _, e := range data.EventsOld {
		slug := e.Slug()
		if old := e.SlugOld(); old != "" {
			writeString(fmt.Sprintf("Redirect /%s /%s\n", old, slug))
		}
		if slugNoBase := e.SlugNoBase(); slugNoBase != slug {
			writeString(fmt.Sprintf("Redirect /%s /%s\n", slugNoBase, slug))
		}
	}
	for _, e := range data.Groups {
		slug := e.Slug()
		if old := e.SlugOld(); old != "" {
			writeString(fmt.Sprintf("Redirect /%s /%s\n", old, slug))
		}
		if slugNoBase := e.SlugNoBase(); slugNoBase != slug {
			writeString(fmt.Sprintf("Redirect /%s /%s\n", slugNoBase, slug))
		}
	}

	writeString("\n# redirect obsolete items\n")
	for _, e := range data.EventsObsolete {
		writeString(fmt.Sprintf("Redirect /%s /\n", e.Slug()))
	}
	for _, e := range data.GroupsObsolete {
		writeString(fmt.Sprintf("Redirect /%s /lauftreffs.html\n", e.Slug()))
	}

	return writeErr
}

func createManifestJSON(config utils.Config, outDir utils.Path) error {
	if err := utils.MakeDir(outDir.String()); err != nil {
		return err
	}

	fileName := outDir.Join("manifest.json")

	destination, err := os.Create(fileName)
	if err != nil {
		return err
	}
	defer destination.Close()

	var writeErr error
	writeString := func(s string) {
		if writeErr != nil {
			return
		}
		_, writeErr = destination.WriteString(s)
	}

	writeString("{\n")
	writeString("    \"name\": \"" + config.Website.Name + "\",\n")
	writeString("    \"short_name\": \"" + config.Website.Name + "\",\n")
	writeString("    \"icons\": [\n")
	writeString("        {\n")
	writeString("            \"src\": \"/android-chrome-192x192.png\",\n")
	writeString("            \"sizes\": \"192x192\",\n")
	writeString("            \"type\": \"image/png\"\n")
	writeString("        },\n")
	writeString("        {\n")
	writeString("            \"src\": \"/android-chrome-512x512.png\",\n")
	writeString("            \"sizes\": \"512x512\",\n")
	writeString("            \"type\": \"image/png\"\n")
	writeString("        }\n")
	writeString("    ],\n")
	writeString("    \"theme_color\": \"#4455F6\",\n")
	writeString("    \"background_color\": \"#4455F6\",\n")
	writeString("    \"start_url\": \"" + config.Website.Url + "\",\n")
	writeString("    \"display\": \"standalone\"\n")
	writeString("}\n")

	return writeErr
}

func createRobotsTxt(config utils.Config, outDir utils.Path) error {
	if err := utils.MakeDir(outDir.String()); err != nil {
		return err
	}

	fileName := outDir.Join("robots.txt")

	destination, err := os.Create(fileName)
	if err != nil {
		return err
	}
	defer destination.Close()

	var writeErr error
	writeString := func(s string) {
		if writeErr != nil {
			return
		}
		_, writeErr = destination.WriteString(s)
	}

	writeString("User-agent: *\n")
	writeString("Allow: /\n")
	writeString("Sitemap: " + config.Website.Url + "/sitemap.xml\n")

	return writeErr
}

func createLlmsTxt(config utils.Config, outDir utils.Path) error {
	if err := utils.MakeDir(outDir.String()); err != nil {
		return err
	}

	fileName := outDir.Join("llms.txt")

	destination, err := os.Create(fileName)
	if err != nil {
		return err
	}
	defer destination.Close()

	var writeErr error
	writeString := func(s string) {
		if writeErr != nil {
			return
		}
		_, writeErr = destination.WriteString(s)
	}

	baseUrl := config.Website.Url

	writeString("# " + config.Website.Name + "\n")
	writeString("\n")
	writeString("> " + config.Website.Name + " is a website listing running events and running groups in and around " + config.City.Name + " (50km radius). It strives to provide a complete and up-to-date overview of the running scene in the region.\n")
	writeString("> The website language is German.\n")
	writeString("\n")
	writeString("## Key Pages\n")
	writeString("\n")
	writeString("- [Laufkalender (Running Events)](" + baseUrl + "/): Upcoming running events in and around " + config.City.Name + "\n")
	writeString("- [Lauftreffs (Running Groups)](" + baseUrl + "/lauftreffs.html): Running groups and clubs in and around " + config.City.Name + "\n")
	writeString("- [Kategorien (Categories)](" + baseUrl + "/tags.html): Event categories\n")
	// also link some important categories: marathon, halbmarathon, 10km, traillauf:
	writeString("	- [Marathon](" + baseUrl + "/tags/marathon.html): Marathon events\n")
	writeString("	- [Halbmarathon](" + baseUrl + "/tags/halbmarathon.html): Half marathon events\n")
	writeString("	- [10km](" + baseUrl + "/tags/10km.html): 10km events\n")
	writeString("	- [Traillauf](" + baseUrl + "/tags/traillauf.html): Trail running events\n")
	writeString("- [Sitemap](" + baseUrl + "/sitemap.html): Full sitemap\n")
	writeString("\n")
	writeString("## Technical\n")
	writeString("\n")
	writeString("- [sitemap.xml](" + baseUrl + "/sitemap.xml): XML sitemap for crawlers\n")
	writeString("- [events.ics](" + baseUrl + "/events.ics): iCalendar feed of upcoming events\n")

	return writeErr
}

func createIndexNowFile(config utils.Config, outDir utils.Path) error {
	if config.IndexNow.Key == "" {
		return nil
	}

	if err := utils.MakeDir(outDir.String()); err != nil {
		return err
	}

	fileName := outDir.Join(config.IndexNow.Key + ".txt")

	destination, err := os.Create(fileName)
	if err != nil {
		return err
	}
	defer destination.Close()

	var writeErr error
	writeString := func(s string) {
		if writeErr != nil {
			return
		}
		_, writeErr = destination.WriteString(s)
	}

	writeString(config.IndexNow.Key)

	return writeErr
}

type CountryData struct {
	slug   string
	events []*events.Event
}

func renderEmbedList(config utils.Config, baseUrl utils.Url, out utils.Path, data TemplateData, tags []string) error {
	countryData := map[string]*CountryData{
		"":           {"embed/trailrun-de.html", make([]*events.Event, 0)}, // Default (Germany)
		"Frankreich": {"embed/trailrun-fr.html", make([]*events.Event, 0)},
		"Schweiz":    {"embed/trailrun-ch.html", make([]*events.Event, 0)},
	}

	hasAnyTag := func(event *events.Event, tags []string) bool {
		for _, tag := range tags {
			for _, eventTag := range event.Tags {
				if eventTag.Name.Sanitized == tag {
					return true
				}
			}
		}
		return false
	}

	// Distribute events into the appropriate country-specific data
	for _, event := range data.Data.Events {
		if event.IsSeparator() {
			continue
		}

		if !hasAnyTag(event, tags) {
			continue
		}

		if d, ok := countryData[event.Location.Country]; ok {
			d.events = append(d.events, event)
		} else {
			return fmt.Errorf("Country '%s' not found in countrySlugs", event.Location.Country)
		}
	}

	// Render templates for each country
	for _, d := range countryData {
		t := EmbedListTemplateData{
			TemplateData: data,
			Events:       d.events,
		}
		t.Canonical = baseUrl.Join(d.slug)
		if err := utils.ExecuteTemplate(config, "embed-list", out.Join(d.slug), t.BasePath, t); err != nil {
			return fmt.Errorf("render embed list for %q: %w", d.slug, err)
		}
	}

	return nil
}

type Generator struct {
	config        utils.Config
	out           utils.Path
	baseUrl       utils.Url
	basePath      string
	now           time.Time
	timestamp     string
	timestampFull string
}

func NewGenerator(
	config utils.Config,
	out utils.Path,
	basePath string,
	now time.Time,
) Generator {
	return Generator{
		config:        config,
		out:           out,
		baseUrl:       utils.Url(config.Website.Url),
		basePath:      basePath,
		now:           now,
		timestamp:     now.Format("2006-01-02"),
		timestampFull: now.Format("2006-01-02 15:04:05"),
	}
}

func (g Generator) PrepareNotificationMessagesJSON(notifications []*events.Notification) (string, error) {
	// filter
	today := g.now
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())

	type message struct {
		Id      int    `json:"id"`
		Start   string `json:"start"`
		End     string `json:"end"`
		Content string `json:"content"`
		Class   string `json:"class"`
	}

	filtered := make([]message, 0, len(notifications))
	for _, m := range notifications {
		// filter out messages whose end date is in the past
		if m.End != "" {
			end, err := utils.ParseDate(m.End)
			if err == nil && end.Before(today) {
				continue
			}
		}
		filtered = append(filtered, message{m.Id, m.Start, m.End, m.Content, m.Class})
	}

	// sort by id ascending
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].Id < filtered[j].Id
	})

	data, err := json.Marshal(filtered)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (g Generator) Generate(eventsData events.Data) error {
	// Prepare assets
	resourceManager := resources.NewResourceManager(".", string(g.out))
	resourceManager.CopyExternalAssets()
	if resourceManager.Error != nil {
		return fmt.Errorf("failed to copy external assets: %v", resourceManager.Error)
	}
	resourceManager.CopyStaticAssets()
	if resourceManager.Error != nil {
		return fmt.Errorf("failed to copy static assets: %v", resourceManager.Error)
	}

	// create ics files for events
	createCalendarsForEvents := func(eventList []*events.Event) error {
		for _, event := range eventList {
			if event.IsSeparator() {
				continue
			}
			calendar := event.CalendarSlug()
			if err := events.CreateEventCalendar(g.config, event, g.now, g.baseUrl.Join(calendar), g.out.Join(calendar)); err != nil {
				return fmt.Errorf("create event calendar: %v", err)
			}
			event.Calendar = "/" + calendar
		}
		return nil
	}
	if err := createCalendarsForEvents(eventsData.Events); err != nil {
		return err
	}
	/*
		if err := createCalendarsForEvents(eventsData.EventsOld); err != nil {
			return err
		}
	*/

	// Create calendar files for all upcoming events
	if err := events.CreateCalendar(g.config, eventsData.Events, g.now, g.baseUrl.Join("events.ics"), g.out.Join("events.ics")); err != nil {
		return fmt.Errorf("create events.ics: %v", err)
	}

	sitemap := utils.CreateSitemap(g.baseUrl)
	latestLastmod := func(eventLists ...[]*events.Event) (time.Time, error) {
		var latest time.Time
		for _, eventList := range eventLists {
			for _, event := range eventList {
				if event.IsSeparator() {
					continue
				}
				lastmod, err := event.Lastmod()
				if err != nil {
					return time.Time{}, err
				}
				if lastmod.After(latest) {
					latest = lastmod
				}
			}
		}
		return latest, nil
	}
	sitemap.AddCategory("Allgemein")
	sitemap.AddCategory("Laufveranstaltungen")
	sitemap.AddCategory("Vergangene Laufveranstaltungen")
	sitemap.AddCategory("Kategorien")
	sitemap.AddCategory("Serien")
	sitemap.AddCategory("Lauftreffs")

	breadcrumbsBase := utils.InitBreadcrumbs(utils.CreateLink(g.config.Website.Name, "/"))
	breadcrumbsEvents := breadcrumbsBase.Push(utils.CreateLink("Laufveranstaltungen", "/"))
	breadcrumbsTags := breadcrumbsEvents.Push(utils.CreateLink("Kategorien", "/tags.html"))
	breadcrumbsSeries := breadcrumbsEvents.Push(utils.CreateLink("Serien", "/series.html"))
	breadcrumbsGroups := breadcrumbsBase.Push(utils.CreateLink("Lauftreffs", "/lauftreffs.html"))
	breadcrumbsInfo := breadcrumbsBase.Push(utils.CreateLink("Info", "/info.html"))

	notificationMessagesJSON, err := g.PrepareNotificationMessagesJSON(eventsData.Notifications)
	if err != nil {
		return fmt.Errorf("prepare notification messages JSON: %w", err)
	}

	commondata := CommonData{
		g.config,
		g.timestamp,
		g.timestampFull,
		string(g.baseUrl),
		g.basePath,
		&eventsData,
		resourceManager.JsFiles,
		resourceManager.CssFiles,
		resourceManager.UmamiScript,
		notificationMessagesJSON,
	}

	// Render general pages
	renderPage := func(slug, slugFile, template, nav, sitemapCategory, title, description string, breadcrumbs utils.Breadcrumbs) error {
		hasFilter := false
		if template == "events" || template == "groups" {
			hasFilter = true
		}

		data := TemplateData{
			commondata,
			title,
			description,
			nav,
			g.baseUrl.Join(slug),
			slug,
			breadcrumbs,
			"/",
			hasFilter,
		}
		if err := utils.ExecuteTemplate(g.config, template, g.out.Join(slugFile), data.BasePath, data); err != nil {
			return fmt.Errorf("render template %q to %q: %w", template, g.out.Join(slugFile), err)
		}
		if template != "404" {
			sitemap.Add(slug, slugFile, title, sitemapCategory)
		}
		return nil
	}
	renderSubPage := func(slug, slugFile, template, nav, sitemapCategory, title, description string, breadcrumbsParent utils.Breadcrumbs) error {
		breadcrumbs := breadcrumbsParent.Push(utils.CreateLink(title, "/"+slug))
		return renderPage(slug, slugFile, template, nav, sitemapCategory, title, description, breadcrumbs)
	}

	if err := renderPage("", "index.html", "events", "events", "Laufveranstaltungen",
		fmt.Sprintf("%s - Laufkalender für %s", g.config.Website.Name, g.config.City.Name),
		fmt.Sprintf("Liste von Laufveranstaltungen, Lauf-Wettkämpfen, Volksläufen im Raum %s", g.config.City.Name),
		breadcrumbsEvents); err != nil {
		return fmt.Errorf("render index page: %w", err)
	}

	if err := renderPage("tags.html", "tags.html", "tags", "tags", "Kategorien",
		"Kategorien",
		fmt.Sprintf("Liste aller Kategorien von Laufveranstaltungen, Lauf-Wettkämpfen, Volksläufen im Raum %s", g.config.City.Name),
		breadcrumbsTags); err != nil {
		return fmt.Errorf("render tags page: %w", err)
	}

	if err := renderPage("lauftreffs.html", "lauftreffs.html", "groups", "groups", "Lauftreffs",
		fmt.Sprintf("Lauftreffs im Raum %s", g.config.City.Name),
		fmt.Sprintf("Liste von Lauftreffs, Laufgruppen, Lauf-Trainingsgruppen im Raum %s", g.config.City.Name),
		breadcrumbsGroups); err != nil {
		return fmt.Errorf("render groups page: %w", err)
	}

	if err := renderPage("series.html", "series.html", "series", "series", "Serien",
		"Lauf-Serien",
		fmt.Sprintf("Liste aller Serien von Laufveranstaltungen, Lauf-Wettkämpfen, Volksläufen im Raum %s", g.config.City.Name),
		breadcrumbsSeries); err != nil {
		return fmt.Errorf("render series page: %w", err)
	}

	if err := renderPage("info.html", "info.html", "info", "info", "Allgemein",
		"Info",
		fmt.Sprintf("Kontaktmöglichkeiten, allgemeine & technische Informationen über %s", g.config.Website.Name),
		breadcrumbsInfo); err != nil {
		return fmt.Errorf("render info page: %w", err)
	}

	if err := renderSubPage("datenschutz.html", "datenschutz.html", "datenschutz", "datenschutz", "Allgemein",
		"Datenschutz",
		fmt.Sprintf("Datenschutzerklärung von %s", g.config.Website.Name),
		breadcrumbsInfo); err != nil {
		return fmt.Errorf("render subpage %q: %w", "datenschutz.html", err)
	}

	if err := renderSubPage("impressum.html", "impressum.html", "impressum", "impressum", "Allgemein",
		"Impressum",
		fmt.Sprintf("Impressum von %s", g.config.Website.Name),
		breadcrumbsInfo); err != nil {
		return fmt.Errorf("render subpage %q: %w", "impressum.html", err)
	}

	if g.config.Pages.Support {
		if err := renderSubPage("support.html", "support.html", "support", "support", "Allgemein",
			fmt.Sprintf("%s unterstützen", g.config.Website.Name),
			fmt.Sprintf("Möglichkeiten %s zu unterstützen", g.config.Website.Name),
			breadcrumbsInfo); err != nil {
			return fmt.Errorf("render subpage %q: %w", "support.html", err)
		}
	}

	if err := renderSubPage("404.html", "404.html", "404", "404", "",
		"404 - Seite nicht gefunden :(",
		fmt.Sprintf("Fehlerseite von %s", g.config.Website.Name),
		breadcrumbsBase); err != nil {
		return fmt.Errorf("render subpage %q: %w", "404.html", err)
	}

	// Render old events lists
	oldYearsLinks := make(map[string]*utils.Link)
	oldYears := make([]*utils.Link, 0, len(eventsData.OldEvents))
	for index, oldEvents := range eventsData.OldEvents {
		url := "/events-old.html"
		if index != 0 {
			url = fmt.Sprintf("/events-old-%s.html", oldEvents.Year)
		}
		oldYearsLinks[oldEvents.Year] = utils.CreateLink(
			fmt.Sprintf("Vergangene Laufveranstaltungen (%s)", oldEvents.Year),
			url,
		)
		oldYears = append(oldYears, utils.CreateLink(
			oldEvents.Year,
			url,
		))
	}
	for index, oldEvents := range eventsData.OldEvents {
		name := fmt.Sprintf("Vergangene Laufveranstaltungen (%s)", oldEvents.Year)
		fname := "events-old.html"
		if index != 0 {
			fname = fmt.Sprintf("events-old-%s.html", oldEvents.Year)
		}
		data := OldEventsTemplateData{
			TemplateData: TemplateData{
				commondata,
				name,
				fmt.Sprintf("Vergangene Laufveranstaltungen, Lauf-Wettkämpfe und Volksläufe im Raum %s (%s) mit Terminen und Details.", g.config.City.Name, oldEvents.Year),
				"events",
				"",
				"",
				breadcrumbsEvents,
				"/",
				true, /*HasFilter */
			},
			Year:   oldEvents.Year,
			Years:  oldYears,
			Events: oldEvents.Events,
		}
		data.SetNameLink(name, fname, breadcrumbsEvents, g.baseUrl)

		if err := utils.ExecuteTemplate(g.config, "events-old", g.out.Join(fname), data.BasePath, data); err != nil {
			return fmt.Errorf("render old events template for %q: %w", oldEvents.Year, err)
		}
		sitemap.Add(fname, fname, name, "Vergangene Laufveranstaltungen")
	}

	// Render events, groups lists
	renderEventList := func(eventList []*events.Event, nav, main, sitemapCategory string, breadcrumbs utils.Breadcrumbs) error {
		eventdata := EventTemplateData{
			TemplateData{
				commondata,
				"",
				"",
				nav,
				"",
				"",
				breadcrumbs,
				main,
				false, /*HasFilter*/
			},
			nil,
		}
		for _, event := range eventList {
			if event.IsSeparator() {
				continue
			}

			eventdata.Main = main
			parentBreadcrumbs := breadcrumbs
			if event.Old {
				if link, ok := oldYearsLinks[fmt.Sprintf("%d", event.Time.Year())]; ok {
					eventdata.Main = link.Url
					parentBreadcrumbs = parentBreadcrumbs.Push(link)
				}
			}

			eventdata.Event = event
			eventdata.Description = event.GenerateDescription()
			slug := event.Slug()
			fileSlug := event.SlugFile()
			name := event.YearName()
			eventdata.SetNameLink(name, slug, parentBreadcrumbs, g.baseUrl)
			if err := utils.ExecuteTemplate(g.config, "event", g.out.Join(fileSlug), eventdata.BasePath, eventdata); err != nil {
				return fmt.Errorf("render event template to %q: %w", g.out.Join(fileSlug), err)
			}
			if !event.Old {
				lastmod, err := event.Lastmod()
				if err != nil {
					return fmt.Errorf("get lastmod for event %q: %w", event.Name.Orig, err)
				}
				sitemap.AddWithLastmod(slug, fileSlug, event.YearName(), sitemapCategory, lastmod)
			}
		}
		return nil
	}
	if err := renderEventList(eventsData.Events, "events", "/", "Laufveranstaltungen", breadcrumbsEvents); err != nil {
		return fmt.Errorf("render event list: %w", err)
	}
	if err := renderEventList(eventsData.EventsOld, "events", "/events-old.html", "Vergangene Laufveranstaltungen", breadcrumbsEvents); err != nil {
		return fmt.Errorf("render old event list: %w", err)
	}
	if err := renderEventList(eventsData.Groups, "groups", "/lauftreffs.html", "Lauftreffs", breadcrumbsGroups); err != nil {
		return fmt.Errorf("render group event list: %w", err)
	}

	// Render tags
	tagdata := TagTemplateData{
		TemplateData{
			commondata,
			"",
			"",
			"tags",
			"",
			"",
			breadcrumbsTags,
			"/tags.html",
			true, /*HasFilter*/
		},
		nil,
	}
	for _, tag := range eventsData.Tags {
		tagdata.Tag = tag
		tagdata.Description = fmt.Sprintf("Laufveranstaltungen der Kategorie '%s' im Raum %s; Vollständige Übersicht mit Terminen, Details und Anmeldelinks für alle Events dieser Kategorie.", tag.Name.Orig, g.config.City.Name)
		slug := tag.Slug()
		tagdata.SetNameLink(tag.Name.Orig, slug, breadcrumbsTags, g.baseUrl)
		tagdata.Title = fmt.Sprintf("Laufveranstaltungen der Kategorie '%s'", tag.Name.Orig)
		tagdata.SlugOther = tag.SlugArchive()
		if err := utils.ExecuteTemplate(g.config, "tag", g.out.Join(slug), tagdata.BasePath, tagdata); err != nil {
			return fmt.Errorf("render tag template to %q: %w", g.out.Join(slug), err)
		}
		lastmod, err := latestLastmod(tag.Events, tag.Groups)
		if err != nil {
			return fmt.Errorf("get lastmod for tag %q: %w", tag.Name.Orig, err)
		}
		sitemap.AddWithLastmod(slug, slug, tag.Name.Orig, "Kategorien", lastmod)

		tagdata.Description = fmt.Sprintf("Vergangene Laufveranstaltungen der Kategorie '%s' im Raum %s; Vollständige Übersicht mit Terminen, Details und Anmeldelinks für alle Events dieser Kategorie.", tag.Name.Orig, g.config.City.Name)
		slug = tag.SlugArchive()
		tagdata.Canonical = g.baseUrl.Join(slug)
		tagdata.Breadcrumbs = tagdata.Breadcrumbs.Push(utils.CreateLink("Archiv", "/"+slug))
		tagdata.Title = fmt.Sprintf("Vergangene Laufveranstaltungen der Kategorie '%s'", tag.Name.Orig)
		tagdata.SlugOther = tag.Slug()
		if err := utils.ExecuteTemplate(g.config, "tag-archive", g.out.Join(slug), tagdata.BasePath, tagdata); err != nil {
			return fmt.Errorf("render tag template to %q: %w", g.out.Join(slug), err)
		}
		lastmod, err = latestLastmod(tag.EventsOld)
		if err != nil {
			return fmt.Errorf("get lastmod for archived tag %q: %w", tag.Name.Orig, err)
		}
		sitemap.AddWithLastmod(slug, slug, tag.Name.Orig+" (Archiv)", "Kategorien", lastmod)
	}

	// Special rendering of the "traillauf" (+ related) tag
	data := TemplateData{commondata, "", "", "", "", "", breadcrumbsBase, "/", false /*HasFilter*/}
	var tags []string
	tags = append(tags, "traillauf", "berglauf", "crosslauf", "orientierungslauf")
	if err := renderEmbedList(g.config, g.baseUrl, g.out, data, tags); err != nil {
		return fmt.Errorf("create embed lists: %v", err)
	}

	// Render series
	renderSeries := func(series []*events.Serie) error {
		seriedata := SerieTemplateData{
			TemplateData{
				commondata,
				"",
				"",
				"series",
				"",
				"",
				breadcrumbsSeries,
				"/series.html",
				true, /*HasFilter*/
			},
			nil,
		}
		for _, s := range series {
			seriedata.Serie = s
			seriedata.Description = fmt.Sprintf("Lauf-Serie '%s'", s.Name)
			slug := s.Slug()
			seriedata.SetNameLink(s.Name.Orig, slug, breadcrumbsSeries, g.baseUrl)
			if err := utils.ExecuteTemplate(g.config, "serie", g.out.Join(slug), seriedata.BasePath, seriedata); err != nil {
				return fmt.Errorf("render serie template to %q: %w", g.out.Join(slug), err)
			}
			lastmod, err := latestLastmod(s.Events, s.EventsOld, s.Groups)
			if err != nil {
				return fmt.Errorf("get lastmod for series %q: %w", s.Name.Orig, err)
			}
			sitemap.AddWithLastmod(slug, slug, s.Name.Orig, "Serien", lastmod)
		}
		return nil
	}
	if err := renderSeries(eventsData.Series); err != nil {
		return fmt.Errorf("render series: %w", err)
	}
	if err := renderSeries(eventsData.SeriesOld); err != nil {
		return fmt.Errorf("render old series: %w", err)
	}

	// Render sitemap
	if err := sitemap.Gen(g.out.Join("sitemap.xml"), g.out); err != nil {
		return fmt.Errorf("generate sitemap: %w", err)
	}
	sitemapTemplate := SitemapTemplateData{
		TemplateData{
			commondata,
			fmt.Sprintf("Sitemap von %s", g.config.Website.Name),
			fmt.Sprintf("Sitemap von %s", g.config.Website.Name),
			"",
			fmt.Sprintf("%s/sitemap.html", g.baseUrl),
			"/sitemap.html",
			breadcrumbsBase.Push(utils.CreateLink("Sitemap", "/sitemap.html")),
			"/",
			false, /*HasFilter*/
		},
		sitemap.GenHTML(),
	}
	if err := utils.ExecuteTemplate(g.config, "sitemap", g.out.Join("sitemap.html"), sitemapTemplate.BasePath, sitemapTemplate); err != nil {
		return fmt.Errorf("render sitemap template to %q: %w", g.out.Join("sitemap.html"), err)
	}

	// Render .htaccess
	if err := createHtaccess(g.config, eventsData, g.out); err != nil {
		return fmt.Errorf("create .htaccess: %v", err)
	}

	// Render manifest.json
	if err := createManifestJSON(g.config, g.out); err != nil {
		return fmt.Errorf("create manifest.json: %v", err)
	}

	// Render robots.txt
	if err := createRobotsTxt(g.config, g.out); err != nil {
		return fmt.Errorf("create robots.txt: %v", err)
	}

	// Render $indexnow.txt
	if err := createIndexNowFile(g.config, g.out); err != nil {
		return fmt.Errorf("create $indexnow.txt: %v", err)
	}

	// Render llms.txt
	if err := createLlmsTxt(g.config, g.out); err != nil {
		return fmt.Errorf("create llms.txt: %v", err)
	}

	return nil
}
