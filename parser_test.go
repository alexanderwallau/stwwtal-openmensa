package main

import (
	"strings"
	"testing"
	"time"
)

const menuFixture = `
<div class='ui-page' data-role='page' data-date2='2026-07-27'>
  <ul>
    <li class='ui-li-divider groupdivider' data-gid='daily'><div style='margin-right: 1em'>Tagesangebot</div></li>
    <li class='conditional' data-gid='daily' ref='["a","c"]'>
      <h3 class='ui-li-heading'>Gemüse &amp; Reis</h3>
      <p class='next text2share'>3,60 € / 5,20 €</p>
    </li>
    <li class='conditional' data-gid='daily' ref='[&quot;g&quot;]'>
      <h3 class='ui-li-heading'>Pasta</h3>
      <p class='next text2share'>4,00 € / 4,80 € / 6,50 €</p>
    </li>
  </ul>
</div>`

func TestParseMenuHTMLMatchesPublishedMarkup(t *testing.T) {
	section := findDaySection(menuFixture, "2026-07-27")
	if section == "" {
		t.Fatal("day section was not found")
	}
	cats, err := parseMenuHTML(section)
	if err != nil {
		t.Fatal(err)
	}
	if len(cats) != 1 || cats[0].Title != "Tagesangebot" || len(cats[0].Meals) != 2 {
		t.Fatalf("unexpected categories: %#v", cats)
	}

	first, second := cats[0].Meals[0], cats[0].Meals[1]
	if first.Title != "Gemüse & Reis" || strings.Join(first.Allergens, ",") != "a,c" || first.StudentPrice != 360 || first.StaffPrice != 520 || first.GuestPrice != 520 {
		t.Fatalf("first meal mismatch: %#v", first)
	}
	if second.StudentPrice != 400 || second.StaffPrice != 480 || second.GuestPrice != 650 {
		t.Fatalf("second meal prices mismatch: %#v", second)
	}

	xml, err := buildXML("bergische-univ", "2026-07-27", cats)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"<name>Gemüse &amp; Reis</name>",
		"<price role=\"student\">3.60</price>",
		"<price role=\"employee\">4.80</price>",
		"<price role=\"other\">6.50</price>",
	} {
		if !strings.Contains(string(xml), want) {
			t.Errorf("XML is missing %q:\n%s", want, xml)
		}
	}
}

func TestCachePersistsAcrossRestart(t *testing.T) {
	dir := t.TempDir()
	first, err := newCache(dir)
	if err != nil {
		t.Fatal(err)
	}
	first.set("bergische-univ:2026-07-27", []byte("menu"), time.Hour)

	second, err := newCache(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := second.get("bergische-univ:2026-07-27"); !ok || string(got) != "menu" {
		t.Fatalf("restored cache entry = %q, %t; want menu, true", got, ok)
	}
}

func TestParsePrice(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want int
	}{
		{"3,60 €", 360},
		{"10.00 €", 1000},
		{"4 €", 400},
	} {
		if got := parsePrice(tc.in); got != tc.want {
			t.Errorf("parsePrice(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestAllPublishedCanteensAreConfigured(t *testing.T) {
	want := map[string]string{
		"bergische-univ":         "bergische_univ",
		"cafeteria-me-03":        "cafgebme",
		"kneipe-me-04":           "kngebme",
		"music-and-dance":        "mhs",
		"campus-freudenberg":     "ccfme",
		"bistro-am-haspel":       "bihasp",
		"cafeteria-sport-design": "sport_design",
	}
	if len(canteenIDs) != len(want) {
		t.Fatalf("configured %d canteens, want %d", len(canteenIDs), len(want))
	}
	for slug, mensaID := range want {
		if got := canteenIDs[slug]; got != mensaID {
			t.Errorf("canteenIDs[%q] = %q, want %q", slug, got, mensaID)
		}
		if _, ok := canteenInfoMap[slug]; !ok {
			t.Errorf("missing metadata for %q", slug)
		}
	}
}
