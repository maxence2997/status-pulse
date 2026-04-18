package entity

import "testing"

func TestIncidentStatus_CanTransitionTo(t *testing.T) {
	tests := []struct {
		name   string
		from   IncidentStatus
		to     IncidentStatus
		expect bool
	}{
		// A1: investigating can move forward
		{"investigating->identified", IncidentInvestigating, IncidentIdentified, true},
		{"investigating->monitoring", IncidentInvestigating, IncidentMonitoring, true},
		{"investigating->resolved", IncidentInvestigating, IncidentResolved, true},

		// B1: identified transitions
		{"identified->monitoring", IncidentIdentified, IncidentMonitoring, true},
		{"identified->resolved", IncidentIdentified, IncidentResolved, true},
		{"identified->investigating", IncidentIdentified, IncidentInvestigating, false},

		// C1: monitoring transitions
		{"monitoring->resolved", IncidentMonitoring, IncidentResolved, true},
		{"monitoring->investigating", IncidentMonitoring, IncidentInvestigating, false},

		// D1: resolved is terminal
		{"resolved->investigating", IncidentResolved, IncidentInvestigating, false},
		{"resolved->monitoring", IncidentResolved, IncidentMonitoring, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.from.CanTransitionTo(tt.to)
			if got != tt.expect {
				t.Errorf("(%s).CanTransitionTo(%s) = %v, want %v", tt.from, tt.to, got, tt.expect)
			}
		})
	}
}
