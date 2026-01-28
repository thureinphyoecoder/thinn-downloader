package engine

import "time"

type ScaleDecision int

const (
	ScaleHold ScaleDecision = 0
	ScaleUp   ScaleDecision = 1
	ScaleDown ScaleDecision = -1
)

type AdaptiveScaler struct {
	minWorkers int
	maxWorkers int

	lastSpeed int64
	lastEff   float64
	lastCheck time.Time

	cooldown time.Duration
}

func NewAdaptiveScaler(min, max int) *AdaptiveScaler {
	return &AdaptiveScaler{
		minWorkers: min,
		maxWorkers: max,
		cooldown:   500 * time.Millisecond,
	}
}

// speed = bytes/sec (global)
// currentWorkers = active workers
func (s *AdaptiveScaler) DecideExtreme(speed int64, workers int) (ScaleDecision, int) {
	now := time.Now()
	if now.Sub(s.lastCheck) < s.cooldown {
		return ScaleHold, 0
	}
	s.lastCheck = now

	if speed <= 0 {
		return ScaleHold, 0
	}

	// warmup: always ramp
	if workers < 16 {
		return ScaleUp, 8
	}

	if s.lastSpeed == 0 {
		s.lastSpeed = speed
		return ScaleUp, 8
	}

	gain := float64(speed) / float64(s.lastSpeed)
	s.lastSpeed = speed

	// 🚀 keep pushing until we clearly stall
	if gain >= 0.98 && workers < s.maxWorkers {
		add := 8
		if workers >= 32 {
			add = 4
		}
		return ScaleUp, add
	}

	// 🐢 only scale down on real collapse
	if gain <= 0.6 && workers > s.minWorkers {
		return ScaleDown, workers / 2
	}

	return ScaleHold, 0
}
