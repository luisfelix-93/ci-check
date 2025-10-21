package main

import (
	"fmt"
	"os"

	"github.com/luisfelix-93/ci-check/internal/display"
	"github.com/luisfelix-93/ci-check/internal/parser"
	"github.com/spf13/cobra"
)
func main() {
	var platform string
	var rootCmd = &cobra.Command{
		Use: "ci-check [filepath]",
		Short: "Uma ferramenta CLI para simular pipelines de CI/CD locais",
		Args: cobra.ExactArgs(1),
		Run: func (cmd *cobra.Command, args []string)  {
			filepath := args[0]
			runSimulation(filepath, platform)
		},
	}
	rootCmd.Flags().StringVarP(&platform, "platform", "p", "github", "Plataforma de CI/CD (github, gitlab)")

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func runSimulation(filepath string, platform string) {
	content, err := os.ReadFile(filepath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao ler o arquivo %s: %v\n", filepath, err)
		os.Exit(1)
	}

	var parsedPipeline parser.Pipeline
	switch platform {
	case "github":
		parsedPipeline, err = parser.ParseGitHubYAML(content)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Erro ao parsear o pipeline do GitHub: %v\n", err)
			os.Exit(1)
		}
	case "gitlab":
		parsedPipeline, err = parser.ParseGitLab(content)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Erro ao parsear o pipeline do GitLab: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "Plataforma '%s' não suportada.\n", platform)
		os.Exit(1)
	}

	display.PrintPipeline(parsedPipeline)
}
