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

// Template is a saved click configuration.
type Template struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Region      Region `json:"region"`
	IntervalSec int    `json:"intervalSec"`
}

func (t Template) Valid() bool {
	return t.Name != "" && t.Region.Valid() && t.IntervalSec >= 1
}
