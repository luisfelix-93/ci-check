package display

import (
	"fmt"
	"strings"

	"github.com/luisfelix-93/ci-check/internal/parser"
)

func PrintPipeline(p parser.Pipeline) {
	fmt.Printf("\n--- Simulação de Pipeline: %s ---\n\n", p.Name)

	for _, job := range p.Jobs {
		fmt.Printf("Job: %s\n", job.Name)
		if len(job.Needs) > 0 {
			fmt.Printf("   - Depende de: %s\n", strings.Join(job.Needs, ", "))
		}

		fmt.Printf("  - Passos (Steps):")
		for _,step := range job.Steps {
			fmt.Printf("   - %s\n", step.Name)
			if step.Command != "" {
				fmt.Printf("       └── `%s`\n", step.Command)
			}
		}
		fmt.Println()
	}
}