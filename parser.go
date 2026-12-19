package main

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// canteenIDs maps canteen slugs to the mensa IDs used by wuppertal.my-mensa.de.
var canteenIDs = map[string]string{
	"bergische-univ":         "bergische_univ",
	"cafeteria-me-03":        "cafgebme",
	"kneipe-me-04":           "kngebme",
	"music-and-dance":        "mhs",
	"campus-freudenberg":     "ccfme",
	"bistro-am-haspel":       "bihasp",
	"cafeteria-sport-design": "sport_design",
}

// CanteenInfo holds static metadata for a canteen.
type CanteenInfo struct {
	Name      string
	Address   string
	City      string
	Phone     string
	Latitude  float64
	Longitude float64
	// Hours contains opening hours for Mon–Sun (index 0=Mon … 6=Sun).
	// An empty string means closed that day.
	Hours [7]string
}

// canteenInfoMap holds the static metadata for each canteen.
var canteenInfoMap = map[string]CanteenInfo{
	"bergische-univ": {
		Name:      "Mensa ME 02",
		Address:   "Max-Horkheimer-Straße 15, 42119 Wuppertal",
		City:      "Wuppertal",
		Phone:     "+49 202 439-0",
		Latitude:  51.246716,
		Longitude: 7.147121,
		Hours:     [7]string{"11:30-14:30", "11:30-14:30", "11:30-14:30", "11:30-14:30", "11:30-14:30", "", ""},
	},
	"cafeteria-me-03": {
		Name: "C@feteria ME 03", Address: "Max-Horkheimer-Straße 15, 42119 Wuppertal", City: "Wuppertal", Phone: "+49 202 439-2554",
		Latitude: 51.246451, Longitude: 7.146933,
		Hours: [7]string{"08:00-15:30", "08:00-15:30", "08:00-15:30", "08:00-15:30", "08:00-15:30", "", ""},
	},
	"kneipe-me-04": {
		Name: "Kneipe ME 04", Address: "Max-Horkheimer-Straße 15, 42119 Wuppertal", City: "Wuppertal", Phone: "+49 202 439-2556",
		Latitude: 51.246353, Longitude: 7.146788,
		Hours: [7]string{"12:00-21:00", "12:00-21:00", "12:00-21:00", "12:00-21:00", "12:00-17:00", "", ""},
	},
	"music-and-dance": {
		Name: "Mensa Hochschule für Musik und Tanz", Address: "Sedanstraße 15, 42275 Wuppertal", City: "Wuppertal", Phone: "+49 202 2543173",
		Latitude: 51.272310, Longitude: 7.195390,
		Hours: [7]string{"08:30-15:30", "08:30-15:30", "08:30-15:30", "08:30-15:30", "", "", ""},
	},
	"campus-freudenberg": {
		Name: "Cafeteria Campus Freudenberg FME", Address: "Rainer-Gruenter-Straße 21, 42119 Wuppertal", City: "Wuppertal", Phone: "+49 202 439-1002",
		Latitude: 51.238982, Longitude: 7.162211,
		Hours: [7]string{"07:45-14:45", "07:45-14:45", "07:45-14:45", "07:45-14:45", "07:45-14:30", "", ""},
	},
	"bistro-am-haspel": {
		Name: "Bistro am Haspel", Address: "Pauluskirchstraße 7, 42285 Wuppertal", City: "Wuppertal", Phone: "+49 202 439-4066",
		Latitude: 51.259417, Longitude: 7.167247,
		Hours: [7]string{"07:45-15:30", "07:45-15:30", "07:45-15:30", "07:45-15:30", "07:45-15:00", "", ""},
	},
	"cafeteria-sport-design": {
		Name: "Cafeteria Sport + Design", Address: "Gaußstraße 20, 42119 Wuppertal", City: "Wuppertal", Phone: "+49 202 439-2939",
		Latitude: 51.244251, Longitude: 7.150092,
		Hours: [7]string{"07:45-14:00", "07:45-14:00", "07:45-14:00", "07:45-14:00", "07:45-14:00", "", ""},
	},
}

const mensaBaseURL = "https://wuppertal.my-mensa.de/essen.php"

// Meal holds a single menu item and its metadata.
type Meal struct {
	Title        string
	Allergens    []string
	Additives    []string
	StudentPrice int // euro cents
	StaffPrice   int // euro cents
	GuestPrice   int // euro cents
}

// Category holds a named group of meals.
type Category struct {
	Title string
	Meals []*Meal
}

// FetchMenu downloads and parses the menu for a given canteen and date.
// date must be in YYYY-MM-DD format.
func FetchMenu(canteen, date string) ([]*Category, error) {
	mensaID, ok := canteenIDs[canteen]
	if !ok {
		return nil, fmt.Errorf("unknown canteen %q", canteen)
	}

	if _, err := time.Parse("2006-01-02", date); err != nil {
		return nil, fmt.Errorf("parse date: %w", err)
	}

	url := mensaBaseURL + "?hyp=1&lang=de&mensa=" + mensaID
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("User-Agent", "stwwtal-openmensa/1.0 (+https://github.com/alexanderwallau/stwwtal-openmensa)")
	req.Header.Set("Accept", "text/html")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("upstream returned %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}

	section := findDaySection(string(body), date)
	if section == "" {
		return nil, nil // no meals for this date (e.g. weekend or out-of-week)
	}
	return parseMenuHTML(section)
}

// pageSectionRe matches the opening tag of a jQuery Mobile "page" div.
var pageSectionRe = regexp.MustCompile(`(?is)<div\b[^>]*\bdata-role\s*=\s*(?:"page"|'page')[^>]*>`)

// attrValue returns an HTML attribute value without depending on the order of
// attributes or whether the publisher used single or double quotes.
func attrValue(rawAttrs, name string) string {
	re := regexp.MustCompile(`(?is)\b` + regexp.QuoteMeta(name) + `\s*=\s*(?:"([^"]*)"|'([^']*)')`)
	if m := re.FindStringSubmatch(rawAttrs); m != nil {
		if m[1] != "" {
			return html.UnescapeString(m[1])
		}
		return html.UnescapeString(m[2])
	}
	return ""
}

// findDaySection extracts the HTML subsection for the given date.
// The source page embeds one "page" div per day identified by data-date2="YYYY-MM-DD".
func findDaySection(pageHTML, date string) string {
	positions := pageSectionRe.FindAllStringIndex(pageHTML, -1)
	for i, pos := range positions {
		start := pos[0]
		end := len(pageHTML)
		if i+1 < len(positions) {
			end = positions[i+1][0]
		}
		section := pageHTML[start:end]
		if attrValue(section, "data-date2") == date {
			return section
		}
	}
	return ""
}

// tokenRe matches either an HTML tag or a text node.
// Group 1: closing slash; Group 2: tag name; Group 3: raw attrs; Group 4: text content.
var tokenRe = regexp.MustCompile(`(?s)<(/?)\s*(\w[\w-]*)([^>]*)>|([^<]+)`)

// dataGidRe extracts the data-gid attribute value.
// Parser mode constants.
const (
	mInit      = "INIT"
	mCatDiv    = "CAT_DIV"
	mMealH3    = "MEAL_H3"
	mMealPrice = "MEAL_PRICE"
)

type mensaParser struct {
	// category metadata
	gidToName map[string]string
	gidOrder  []string
	gidSeen   map[string]bool

	// meal results
	mealsByGID map[string][]*Meal

	// parsing state
	mode         string
	currGID      string // gid of the current groupdivider
	expectCatDiv bool   // true after a groupdivider li, waiting for its name div
	currMeal     *Meal
	currMealGID  string
}

func newMensaParser() *mensaParser {
	return &mensaParser{
		gidToName:  make(map[string]string),
		gidSeen:    make(map[string]bool),
		mealsByGID: make(map[string][]*Meal),
		mode:       mInit,
	}
}

// flushMeal saves the current meal into mealsByGID if it has a title.
func (p *mensaParser) flushMeal() {
	if p.currMeal == nil {
		return
	}
	if p.currMeal.Title == "" {
		p.currMeal = nil
		return
	}
	p.mealsByGID[p.currMealGID] = append(p.mealsByGID[p.currMealGID], p.currMeal)
	p.currMeal = nil
}

// tag processes an opening HTML tag.
func (p *mensaParser) tag(tagName, rawAttrs string) {
	switch tagName {
	case "li":
		p.flushMeal()
		p.mode = mInit
		p.expectCatDiv = false

		if strings.Contains(strings.ToLower(rawAttrs), "groupdivider") {
			if gid := attrValue(rawAttrs, "data-gid"); gid != "" {
				p.currGID = gid
				if !p.gidSeen[p.currGID] {
					p.gidSeen[p.currGID] = true
					p.gidOrder = append(p.gidOrder, p.currGID)
				}
				p.expectCatDiv = true
			}
		} else if strings.Contains(strings.ToLower(rawAttrs), "conditional") {
			gid := attrValue(rawAttrs, "data-gid")
			var codes []string
			if ref := attrValue(rawAttrs, "ref"); ref != "" {
				_ = json.Unmarshal([]byte(ref), &codes)
			}
			p.currMeal = &Meal{Allergens: codes}
			p.currMealGID = gid
		}

	case "div":
		if p.expectCatDiv && strings.Contains(rawAttrs, "margin-right") {
			p.mode = mCatDiv
			p.expectCatDiv = false
		}

	case "h3":
		if p.currMeal != nil && strings.Contains(rawAttrs, "ui-li-heading") {
			p.mode = mMealH3
		}

	case "p":
		if p.currMeal != nil &&
			strings.Contains(rawAttrs, "next") &&
			strings.Contains(rawAttrs, "text2share") {
			p.mode = mMealPrice
		}
	}
}

// closingTag processes a closing HTML tag.
func (p *mensaParser) closingTag(tagName string) {
	switch tagName {
	case "div":
		if p.mode == mCatDiv {
			p.mode = mInit
		}
	case "h3":
		if p.mode == mMealH3 {
			if p.currMeal != nil {
				p.currMeal.Title = strings.TrimSpace(p.currMeal.Title)
			}
			p.mode = mInit
		}
	case "p":
		if p.mode == mMealPrice {
			p.mode = mInit
		}
	}
}

var priceRe = regexp.MustCompile(`\d+(?:[.,]\d{1,2})?`)

// parsePrice returns the first monetary value in euro cents.
// It accepts both the German decimal comma used by My-Mensa and a decimal dot.
func parsePrice(s string) int {
	price := priceRe.FindString(s)
	if price == "" {
		return 0
	}
	parts := strings.FieldsFunc(price, func(r rune) bool { return r == ',' || r == '.' })
	euros := 0
	for _, d := range parts[0] {
		euros = euros*10 + int(d-'0')
	}
	cents := 0
	if len(parts) == 2 {
		fraction := parts[1] + "00"
		cents = int(fraction[0]-'0') * 10
		if len(parts[1]) > 1 {
			cents += int(fraction[1] - '0')
		}
	}
	return euros*100 + cents
}

// parsePrices parses the price columns in their displayed order. The menu has
// either student/guest or student/staff/guest prices.
func parsePrices(s string) (student, staff, guest int) {
	values := priceRe.FindAllString(s, -1)
	if len(values) == 0 {
		return 0, 0, 0
	}
	student = parsePrice(values[0])
	switch len(values) {
	case 1:
		return student, 0, 0
	case 2:
		guest = parsePrice(values[1])
		staff = guest // The source has no separate employee column in this form.
	default:
		staff = parsePrice(values[1])
		guest = parsePrice(values[2])
	}
	return student, staff, guest
}

// data processes a text node, respecting the current parser mode.
func (p *mensaParser) data(raw string) {
	s := html.UnescapeString(raw)
	// Strip soft hyphens inserted for line-breaking.
	s = strings.ReplaceAll(s, "\u00AD", "")
	s = strings.TrimSpace(s)
	if s == "" {
		return
	}
	switch p.mode {
	case mCatDiv:
		if p.gidToName[p.currGID] != "" {
			p.gidToName[p.currGID] += " "
		}
		p.gidToName[p.currGID] += s

	case mMealH3:
		if p.currMeal != nil {
			if p.currMeal.Title != "" {
				p.currMeal.Title += " "
			}
			p.currMeal.Title += s
		}

	case mMealPrice:
		if p.currMeal != nil && priceRe.MatchString(s) {
			stu, sta, gue := parsePrices(s)
			p.currMeal.StudentPrice = stu
			p.currMeal.StaffPrice = sta
			p.currMeal.GuestPrice = gue
			p.mode = mInit // only read the first price occurrence
		}
	}
}

// result finalises parsing and returns the collected categories.
func (p *mensaParser) result() []*Category {
	p.flushMeal()

	// Include any gids that have meals but were never seen as a groupdivider.
	for gid := range p.mealsByGID {
		if !p.gidSeen[gid] {
			p.gidSeen[gid] = true
			p.gidOrder = append(p.gidOrder, gid)
		}
	}

	var cats []*Category
	for _, gid := range p.gidOrder {
		meals := p.mealsByGID[gid]
		if len(meals) == 0 {
			continue
		}
		name := p.gidToName[gid]
		if name == "" {
			name = "Sonstiges"
		}
		cats = append(cats, &Category{Title: name, Meals: meals})
	}
	return cats
}

// parseMenuHTML tokenises the day-section HTML fragment and extracts meal data.
func parseMenuHTML(htmlStr string) ([]*Category, error) {
	p := newMensaParser()
	for _, m := range tokenRe.FindAllStringSubmatch(htmlStr, -1) {
		closing, tagName, attrs, text := m[1], strings.ToLower(m[2]), m[3], m[4]
		if text != "" {
			p.data(text)
		} else if closing == "" && tagName != "" {
			p.tag(tagName, attrs)
		} else if closing == "/" && tagName != "" {
			p.closingTag(tagName)
		}
	}
	return p.result(), nil
}
