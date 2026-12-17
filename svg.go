package main

import (
	"bytes"
	_ "embed"
	"os"
	"path/filepath"
	"text/template"
)

//go:embed plan.svg.tmpl
var svgSource string

var svgTemplate = template.Must(template.New("plan").Parse(svgSource))

type diagramStep struct {
	Step
	Y    int
	Last bool
}

type column struct {
	X, Number int
	Start     State
	FromY     int // center of the previous round's last attempted action
	Steps     []diagramStep
}

type diagram struct {
	Width, Height, Footer int
	Columns               []column
	Stats                 Stats
	Final                 State
}

func layout(trace Trace) diagram {
	const (
		columnWidth = 560
		rowHeight   = 144
		cardHeight  = 84
	)
	d := diagram{
		Width: max(1, len(trace.Rounds)) * columnWidth,
		Stats: trace.Stats(),
		Final: trace.Final,
	}
	rows, fromY := 1, 0
	for i, round := range trace.Rounds {
		col := column{X: 48 + columnWidth*i, Number: i + 1, Start: round.Start, FromY: fromY}
		offset := 0
		if i > 0 {
			offset = 1 // show the new observation above the revised plan
		}
		for j, step := range round.Steps() {
			y := (offset + j) * rowHeight
			col.Steps = append(col.Steps, diagramStep{step, y, j == len(round.Plan)-1})
			if j < len(round.Attempts) {
				fromY = y + cardHeight/2
			}
		}
		rows = max(rows, offset+max(1, len(col.Steps)))
		d.Columns = append(d.Columns, col)
	}
	d.Footer = 204 + (rows-1)*rowHeight + cardHeight + 42
	d.Height = d.Footer + 108
	return d
}

func renderSVG(trace Trace) ([]byte, error) {
	var buf bytes.Buffer
	if err := svgTemplate.Execute(&buf, layout(trace)); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func saveSVG(path string, trace Trace) error {
	data, err := renderSVG(trace)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
