package main

import (
	"encoding/xml"
	"slices"
	"strings"
	"testing"
)

func TestSVGShowsActualExecution(t *testing.T) {
	w := NewWorld(Replan)
	trace, err := Run(w.Observe(), w.Execute)
	if err != nil {
		t.Fatal(err)
	}
	data, err := renderSVG(trace)
	if err != nil {
		t.Fatal(err)
	}
	var svg struct {
		XMLName xml.Name `xml:"http://www.w3.org/2000/svg svg"`
		Groups  []struct {
			Plan   int `xml:"data-plan,attr"`
			Groups []struct {
				Class string   `xml:"class,attr"`
				Text  []string `xml:"text"`
			} `xml:"g"`
		} `xml:"g"`
	}
	if err := xml.Unmarshal(data, &svg); err != nil {
		t.Fatal(err)
	}
	var steps []string
	for _, group := range svg.Groups {
		if group.Plan == 0 {
			continue
		}
		for _, g := range group.Groups {
			if strings.HasPrefix(g.Class, "step ") {
				steps = append(steps, strings.Join(g.Text, " / "))
			}
		}
	}
	want := []string{
		"Prepare label / done",
		"Reserve Case A / case unavailable / failed",
		"Mount label / skipped",
		"Reserve Case B / done",
		"Mount label in Case B / done",
	}
	if !slices.Equal(steps, want) {
		t.Fatalf("visible steps = %v, want %v", steps, want)
	}
	if !strings.Contains(string(data), "Label preparations: 1.") {
		t.Fatal("missing preparation count in the accessible description")
	}
}

func TestSVGEscapesEventText(t *testing.T) {
	w := NewWorld(Replan)
	trace, err := Run(w.Observe(), w.Execute)
	if err != nil {
		t.Fatal(err)
	}
	const event = "A & B <changed>"
	trace.Rounds[0].Attempts[0].Event = event
	data, err := renderSVG(trace)
	if err != nil {
		t.Fatal(err)
	}
	var svg struct {
		Desc string `xml:"desc"`
	}
	if err := xml.Unmarshal(data, &svg); err != nil || !strings.Contains(svg.Desc, event) {
		t.Fatalf("event did not survive XML round trip: %q, %v", svg.Desc, err)
	}
}
