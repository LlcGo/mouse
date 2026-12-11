package model

const (
	ModeManual   = "manual"
	ModeRecorded = "recorded"
)

// Region is an axis-aligned screen rectangle. Each click picks a random point inside it.
type Region struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

func (r Region) Valid() bool {
	return r.W > 0 && r.H > 0
}

// ClickTarget is one clickable spot inside a Template.
// Manual: Region + IntervalSec (+ Description), filled after box-select.
// Recorded: PointX/PointY + DelayMs (+ Description), from auto-record mode.
type ClickTarget struct {
	Description string `json:"description"`
	Region      Region `json:"region,omitempty"`
	IntervalSec int    `json:"intervalSec,omitempty"`
	PointX      int    `json:"pointX,omitempty"`
	PointY      int    `json:"pointY,omitempty"`
	DelayMs     int    `json:"delayMs,omitempty"`
}

func (c ClickTarget) ValidManual() bool {
	return c.Region.Valid() && c.IntervalSec >= 1
}

func (c ClickTarget) ValidRecorded() bool {
	return c.DelayMs >= 0
}

// Template is a saved click configuration with one or more ClickTargets.
type Template struct {
	ID      string        `json:"id"`
	Name    string        `json:"name"`
	Mode    string        `json:"mode"`
	Targets []ClickTarget `json:"targets"`

	// Legacy fields from older single-region / shared-interval templates.
	IntervalSec int    `json:"intervalSec,omitempty"`
	Region      Region `json:"region,omitempty"`
}

// Normalize migrates legacy templates and fills Mode when missing.
func (t *Template) Normalize() {
	if len(t.Targets) == 0 && t.Region.Valid() {
		sec := t.IntervalSec
		if sec < 1 {
			sec = 1
		}
		t.Targets = []ClickTarget{{
			Description: t.Name,
			Region:      t.Region,
			IntervalSec: sec,
		}}
		t.Region = Region{}
		t.IntervalSec = 0
		t.Mode = ModeManual
		return
	}
	if t.Mode == "" {
		if len(t.Targets) > 0 && t.Targets[0].Region.Valid() {
			t.Mode = ModeManual
		} else {
			t.Mode = ModeRecorded
		}
	}
	if t.Mode == ModeManual {
		for i := range t.Targets {
			if t.Targets[i].IntervalSec < 1 {
				if t.IntervalSec >= 1 {
					t.Targets[i].IntervalSec = t.IntervalSec
				} else {
					t.Targets[i].IntervalSec = 1
				}
			}
		}
	}
}

func (t Template) Valid() bool {
	if t.Name == "" || len(t.Targets) == 0 {
		return false
	}
	t.Normalize()
	switch t.Mode {
	case ModeRecorded:
		for _, c := range t.Targets {
			if !c.ValidRecorded() {
				return false
			}
		}
		return true
	default:
		for _, c := range t.Targets {
			if !c.ValidManual() {
				return false
			}
		}
		return true
	}
}
