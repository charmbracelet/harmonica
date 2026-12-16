package harmonica_test

import (
	"math"
	"testing"

	"github.com/charmbracelet/harmonica"
)

func TestOverdampedSpring(t *testing.T) {
	tests := []struct {
		name                       string
		step, frequency, damping   float64
		position, velocity         float64
		wantPosition, wantVelocity float64
	}{
		{"moderate damping", 0.5, 4, 1.25, 2, 1, 1.027062050911808, -1.962545907379945},
		{"near critical damping", 0.2, 3, 1.0000001, 0.5, -1, 0.3292869889007292, -0.7134550729191721},
		{"strong damping", 1, 2e8, 1e8, 1, 0, 1 / math.E, -1 / math.E},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spring := harmonica.NewSpring(tt.step, tt.frequency, tt.damping)
			position, velocity := spring.Update(tt.position, tt.velocity, 0)
			const tolerance = 1e-12
			if math.Abs(position-tt.wantPosition) <= tolerance && math.Abs(velocity-tt.wantVelocity) <= tolerance {
				return
			}
			t.Errorf("Update() = (%g, %g), want (%g, %g)", position, velocity, tt.wantPosition, tt.wantVelocity)
		})
	}
}
