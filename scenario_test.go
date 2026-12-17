package main

import "testing"

func TestWorldChangeIsDiscoveredOnReservation(t *testing.T) {
	w := NewWorld(Replan)
	start := w.Observe()
	if _, ok := Plan(start); !ok || w.Observe() != start {
		t.Fatal("search must leave the world untouched")
	}

	prep := w.Execute(PrepareLabel)
	if prep.Failure != "" || !prep.Observed.LabelPrepared || !prep.Observed.CaseAAvailable {
		t.Fatalf("unexpected preparation result: %+v", prep)
	}
	changed := State{LabelPrepared: true, CaseBAvailable: true}
	if prep.Event == "" || w.Observe() != changed {
		t.Fatalf("expected case loss after preparation, got %+v", w.Observe())
	}

	failed := w.Execute(ReserveCaseA)
	if failed.Failure != "case unavailable" || failed.Observed != changed || w.Observe() != changed {
		t.Fatalf("failed reservation should reveal the change without side effects: %+v", failed)
	}
	if retry := w.Execute(PrepareLabel); retry.Failure == "" || retry.Event != "" || w.Observe() != changed {
		t.Fatalf("invalid preparation should not trigger a world change: %+v", retry)
	}
}
