package main

import (
	"fmt"
	"math"
	"sort"
)

// Corridor is one monitored urban mobility corridor (a snapshot you supply;
// this agent never fetches live traffic).
type Corridor struct {
	Name         string  `json:"name"`
	Mode         string  `json:"mode"` // bus, brt, car, bike
	SpeedKmh     float64 `json:"speed_kmh"`
	TargetKmh    float64 `json:"target_kmh"`
	BusesPerHour float64 `json:"buses_per_hour"`
	BikeCount    float64 `json:"bike_count"`
	Incidents    int     `json:"incidents"`
}

type CorridorStatus struct {
	Corridor
	Ratio  float64 `json:"ratio"`  // speed / target
	Status string  `json:"status"` // ok | warn | alert
	Reason string  `json:"reason"` // machine-readable reason code
}

type MonitorResult struct {
	Corridors       []CorridorStatus `json:"corridors"`
	AvgSpeedKmh     float64          `json:"avg_speed_kmh"`
	CongestionIndex float64          `json:"congestion_index"` // 0 free .. 100 gridlocked
	TotalBusesHour  float64          `json:"total_buses_per_hour"`
	TotalBikes      float64          `json:"total_bikes"`
	Alerts          []string         `json:"alerts"`
	Counts          map[string]int   `json:"counts"`
}

type MonitorInput struct {
	Corridors []Corridor `json:"corridors"`
}

func classify(c Corridor) (status, reason string, ratio float64) {
	ratio = c.SpeedKmh / c.TargetKmh
	switch {
	case c.Incidents >= 3:
		return "alert", "incidents", ratio
	case ratio < 0.60:
		return "alert", "slow", ratio
	case c.Incidents >= 1:
		return "warn", "incident", ratio
	case ratio < 0.85:
		return "warn", "below_target", ratio
	default:
		return "ok", "flowing", ratio
	}
}

func validate(in MonitorInput) error {
	if len(in.Corridors) == 0 {
		return fmt.Errorf("corridors must not be empty")
	}
	for _, c := range in.Corridors {
		if c.Name == "" {
			return fmt.Errorf("corridor name must not be empty")
		}
		if c.TargetKmh <= 0 {
			return fmt.Errorf("%s: target_kmh must be > 0", c.Name)
		}
		if c.SpeedKmh < 0 || c.BusesPerHour < 0 || c.BikeCount < 0 || c.Incidents < 0 {
			return fmt.Errorf("%s: values must be >= 0", c.Name)
		}
	}
	return nil
}

func round2(x float64) float64 { return math.Round(x*100) / 100 }

func monitor(in MonitorInput) (MonitorResult, error) {
	if err := validate(in); err != nil {
		return MonitorResult{}, err
	}
	res := MonitorResult{Counts: map[string]int{"ok": 0, "warn": 0, "alert": 0}, Alerts: []string{}}
	var speedSum, ratioSum float64
	for _, c := range in.Corridors {
		status, reason, ratio := classify(c)
		res.Corridors = append(res.Corridors, CorridorStatus{
			Corridor: c, Ratio: round2(ratio), Status: status, Reason: reason})
		res.Counts[status]++
		speedSum += c.SpeedKmh
		ratioSum += math.Min(ratio, 1)
		res.TotalBusesHour += c.BusesPerHour
		res.TotalBikes += c.BikeCount
		if status != "ok" {
			res.Alerts = append(res.Alerts, fmt.Sprintf("%s:%s:%s", c.Name, status, reason))
		}
	}
	n := float64(len(in.Corridors))
	res.AvgSpeedKmh = round2(speedSum / n)
	res.CongestionIndex = round2(100 * (1 - ratioSum/n))
	sort.Strings(res.Alerts)
	return res, nil
}

func demoInput() MonitorInput {
	return MonitorInput{Corridors: []Corridor{
		{Name: "Av. Central", Mode: "bus", SpeedKmh: 24, TargetKmh: 30, BusesPerHour: 42, BikeCount: 310, Incidents: 0},
		{Name: "Marginal Norte", Mode: "car", SpeedKmh: 38, TargetKmh: 60, BusesPerHour: 0, BikeCount: 45, Incidents: 2},
		{Name: "Ciclovia do Rio", Mode: "bike", SpeedKmh: 18, TargetKmh: 20, BusesPerHour: 0, BikeCount: 890, Incidents: 0},
		{Name: "Av. Paulista", Mode: "bus", SpeedKmh: 16, TargetKmh: 28, BusesPerHour: 55, BikeCount: 420, Incidents: 1},
		{Name: "Anel Viário", Mode: "car", SpeedKmh: 52, TargetKmh: 70, BusesPerHour: 6, BikeCount: 20, Incidents: 0},
		{Name: "Linha Verde BRT", Mode: "brt", SpeedKmh: 31, TargetKmh: 35, BusesPerHour: 36, BikeCount: 150, Incidents: 0},
	}}
}

func report(r MonitorResult) string {
	out := fmt.Sprintf("Urban Mobility Monitor — corridor snapshot\n"+
		"Average speed: %.1f km/h · congestion index: %.0f/100 · buses/hour: %.0f · bikes counted: %.0f\n"+
		"Status: %d ok · %d warn · %d alert\n\n", r.AvgSpeedKmh, r.CongestionIndex,
		r.TotalBusesHour, r.TotalBikes, r.Counts["ok"], r.Counts["warn"], r.Counts["alert"])
	out += fmt.Sprintf("%-18s %-5s %10s %10s %8s  %s\n", "Corridor", "Mode", "Speed", "Target", "Ratio", "Status")
	for _, c := range r.Corridors {
		out += fmt.Sprintf("%-18s %-5s %8.0f   %8.0f   %6.2f  %s (%s)\n",
			c.Name, c.Mode, c.SpeedKmh, c.TargetKmh, c.Ratio, c.Status, c.Reason)
	}
	if len(r.Alerts) > 0 {
		out += "\nAlerts:\n"
		for _, a := range r.Alerts {
			out += "  ! " + a + "\n"
		}
	}
	out += "\nNote: snapshot you supplied — this agent does not fetch live traffic."
	return out
}
