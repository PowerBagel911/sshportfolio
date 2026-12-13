package content

// Profile is everything the portfolio shows about one person.
type Profile struct {
	Name    string
	Tagline string
	Bio     string
	Jobs    []Job
	Links   []Link
}

// Job is one entry in the work history.
type Job struct {
	Company    string
	Role       string
	Dates      string
	Highlights []string
}

// Link is one way to reach the person. Text is what visitors see,
// URL is where it goes when clicked.
type Link struct {
	Label string // e.g. "GitHub"
	Text  string // shown on screen, e.g. "github.com/PowerBagel911"
	URL   string // full address, e.g. "https://github.com/PowerBagel911"
}
