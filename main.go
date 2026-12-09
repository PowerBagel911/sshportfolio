package main

import (
	"fmt"

	"sshportfolio/content"
)

func main() {
	p := content.Tri

	fmt.Println(p.Name)
	fmt.Println(p.Tagline)
	fmt.Println()
	fmt.Println(p.Bio)
	fmt.Println()

	for _, job := range p.Jobs {
		fmt.Printf("%s — %s (%s)\n", job.Role, job.Company, job.Dates)
		for _, h := range job.Highlights {
			fmt.Println("  •", h)
		}
	}
}
