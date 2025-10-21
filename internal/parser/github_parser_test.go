package parser

import (
	"reflect"
	"sort"
	"testing"
)

func TestParseGitHubYAML(t *testing.T) {
	// YAML de exemplo que vamos usar como entrada
	yamlContent := `
name: Build e Teste
on: [push]
jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout código
        uses: actions/checkout@v3
      - name: Instalar dependências
        run: npm install
  test:
    runs-on: ubuntu-latest
    needs: build
    steps:
      - name: Rodar testes
        run: npm test
`
	// A estrutura que esperamos receber como saída
	expectedPipeline := Pipeline{
		Name: "Build e Teste",
		Jobs: []Job{
			{
				Name:  "build",
				Needs: nil,
				Steps: []Step{
					{Name: "Checkout código", Command: "uses: actions/checkout@v3"},
					{Name: "Instalar dependências", Command: "npm install"},
				},
			},
			{
				Name:  "test",
				Needs: []string{"build"},
				Steps: []Step{
					{Name: "Rodar testes", Command: "npm test"},
				},
			},
		},
	}

	// Chamamos a função
	result, err := ParseGitHubYAML([]byte(yamlContent))
	if err != nil {
		t.Fatalf("ParseGitHubYAML retornou um erro inesperado: %v", err)
	}

	// Ordenamos os jobs pela nome para garantir a consistência do teste
	sort.Slice(result.Jobs, func(i, j int) bool {
		return result.Jobs[i].Name < result.Jobs[j].Name
	})
	sort.Slice(expectedPipeline.Jobs, func(i, j int) bool {
		return expectedPipeline.Jobs[i].Name < expectedPipeline.Jobs[j].Name
	})

	// Comparamos o resultado com o esperado
	if !reflect.DeepEqual(result, expectedPipeline) {
		t.Errorf("O pipeline parseado não corresponde ao esperado.\nGot: %+v\nWant: %+v", result, expectedPipeline)
	}
}