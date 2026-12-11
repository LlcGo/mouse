package model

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
// IntervalSec is asked right after the Region is picked.
type ClickTarget struct {
	Description string `json:"description"`
	Region      Region `json:"region"`
	IntervalSec int    `json:"intervalSec"`
}

func (c ClickTarget) Valid() bool {
	return c.Region.Valid() && c.IntervalSec >= 1
}

// Template is a saved click configuration with one or more ClickTargets.
type Template struct {
	ID      string        `json:"id"`
	Name    string        `json:"name"`
	Targets []ClickTarget `json:"targets"`

	// Legacy fields from older single-region / shared-interval templates.
	IntervalSec int    `json:"intervalSec,omitempty"`
	Region      Region `json:"region,omitempty"`
}

// Normalize migrates legacy templates into per-target IntervalSec + Targets.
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
		return
	}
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

func (t Template) Valid() bool {
	if t.Name == "" || len(t.Targets) == 0 {
		return false
	}
	for _, c := range t.Targets {
		if !c.Valid() {
			return false
		}
	}
	return true
}
