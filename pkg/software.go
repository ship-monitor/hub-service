package pkg

import "fmt"

type Software struct {
	Name    string
	Version string
	Commit  string
	Date    string
}

func (s Software) String() string {
	return fmt.Sprintf("%s@%s", s.Name, s.Version)
}
func (s Software) LongString() string {
	software := fmt.Sprintf("%s@%s", s.Name, s.Version)
	if s.Commit != "" {
		software += " " + s.Commit
	}

	if s.Date != "" {
		software += fmt.Sprintf(" (%s)", s.Date)
	}

	return software
}
