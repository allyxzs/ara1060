package main

import (
	"strings"
	"testing"
)

func TestDemoClassification(t *testing.T) {
	r, err := monitor(demoInput())
	if err != nil {
		t.Fatal(err)
	}
	if r.Counts["ok"] != 2 || r.Counts["warn"] != 3 || r.Counts["alert"] != 1 {
		t.Fatalf("counts = %v, want ok2 warn3 alert1", r.Counts)
	}
	if r.TotalBusesHour != 139 || r.TotalBikes != 1835 {
		t.Fatalf("totals buses=%v bikes=%v", r.TotalBusesHour, r.TotalBikes)
	}
	if len(r.Alerts) != 4 {
		t.Fatalf("alerts = %v", r.Alerts)
	}
}

func TestClassifyRules(t *testing.T) {
	cases := []struct {
		c      Corridor
		status string
	}{
		{Corridor{Name: "a", SpeedKmh: 30, TargetKmh: 30}, "ok"},
		{Corridor{Name: "b", SpeedKmh: 24, TargetKmh: 30}, "warn"},
		{Corridor{Name: "c", SpeedKmh: 10, TargetKmh: 30}, "alert"},
		{Corridor{Name: "d", SpeedKmh: 30, TargetKmh: 30, Incidents: 1}, "warn"},
		{Corridor{Name: "e", SpeedKmh: 30, TargetKmh: 30, Incidents: 3}, "alert"},
	}
	for _, tc := range cases {
		status, _, _ := classify(tc.c)
		if status != tc.status {
			t.Errorf("%s: got %s want %s", tc.c.Name, status, tc.status)
		}
	}
}

func TestValidation(t *testing.T) {
	if _, err := monitor(MonitorInput{}); err == nil {
		t.Error("empty corridors must fail")
	}
	bad := MonitorInput{Corridors: []Corridor{{Name: "x", SpeedKmh: 10, TargetKmh: 0}}}
	if _, err := monitor(bad); err == nil {
		t.Error("target 0 must fail")
	}
}

func TestCongestionIndexBounds(t *testing.T) {
	free := MonitorInput{Corridors: []Corridor{{Name: "x", SpeedKmh: 50, TargetKmh: 50}}}
	r, _ := monitor(free)
	if r.CongestionIndex != 0 {
		t.Errorf("free flow congestion = %v", r.CongestionIndex)
	}
	stuck := MonitorInput{Corridors: []Corridor{{Name: "x", SpeedKmh: 0, TargetKmh: 50}}}
	r, _ = monitor(stuck)
	if r.CongestionIndex != 100 {
		t.Errorf("gridlock congestion = %v", r.CongestionIndex)
	}
}

func TestGraficoDeterministic(t *testing.T) {
	a, b := demoGrafico(), demoGrafico()
	if a != b || !strings.HasPrefix(a, "<svg") || !strings.Contains(a, "#c6f542") {
		t.Error("grafico must be deterministic SVG with lime accent")
	}
}
