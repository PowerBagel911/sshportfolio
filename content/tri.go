package content

var Tri = Profile{
	Name:    "Tri Tran",
	Tagline: "Software engineer · CS @ Melbourne/Naarm",
	Bio:     "Software Engineer and Musician based in Melbourne, Australia. I love to nerd out about many topics which can be Technologies, Music, Finance etc.",
	Jobs: []Job{
		{
			Company: "Quest Payment Systems",
			Role:    "Software Engineer",
			Dates:   "02/2026-Now",
			Highlights: []string{
				"TODO: something you built",
				"TODO: something you improved",
			},
		},
	},
	Links: []Link{
		{Label: "GitHub", Text: "github.com/PowerBagel911", URL: "https://github.com/PowerBagel911"},
		{Label: "LinkedIn", Text: "linkedin.com/in/tri-tran-b711972bb", URL: "https://www.linkedin.com/in/tri-tran-b711972bb/"},
		{Label: "Email", Text: "tdt.tranductri@gmail.com", URL: "mailto:tdt.tranductri@gmail.com"},
	},
}
