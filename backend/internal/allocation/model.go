package allocation

type Rule struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	Type        string `json:"type"`
	Value       int64  `json:"value"`
	Priority    int    `json:"priority"`
	Destination string `json:"destination"`
	Enabled     bool   `json:"enabled"`
}
