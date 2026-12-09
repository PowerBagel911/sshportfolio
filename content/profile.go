package content

// Profile is everything the portfolio shows about one person.
type Profile struct {
	Name    string
	Tagline string
	Bio     string
	Jobs    []Job
}

// Job is one entry in the work history.
type Job struct {
	Company    string
	Role       string
	Dates      string
	Highlights []string
}
