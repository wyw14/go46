package attempt

import "time"

type RetryPlan struct {
	ID string
	State string
	Priority int
	Enabled bool
	Tags map[string]string
	UpdatedAt time.Time
}

func (e RetryPlan) Clone() RetryPlan {
	out := e
	out.Tags = e.Tags
	return out
}

func (e *RetryPlan) AddTag(key, value string) {
	if e.Tags == nil { e.Tags = make(map[string]string) }
	e.Tags[key] = value
}
