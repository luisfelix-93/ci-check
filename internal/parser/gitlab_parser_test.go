package parser

import (
	"reflect"
	"sort"
	"testing"
)

func TestParseGitLab(t *testing.T) {
	// YAML de exemplo para GitLab CI
	gitlabContent := `
stages:
  - build
  - test
  - deploy

build-app:
  stage: build
  script:
    - echo "Building the application..."
    - mkdir build
    - touch build/info.txt

test-app:
  stage: test
  needs: ["build-app"]
  script:
    - echo "Testing the application..."
    - exit 1 # Simula um teste que falha

deploy-app:
  stage: deploy
  needs: ["test-app"]
  script:
    - echo "Deploying..."
`
	// A estrutura que esperamos que nosso parser produza
	expectedPipeline := Pipeline{
		Name: "GitLab CI Pipeline", // Nome padrão, já que GitLab não tem um campo 'name' global
		Jobs: []Job{
			{
				Name:  "build-app",
				Needs: []string{},
				Steps: []Step{
					{Name: "echo \"Building the application...\"", Command: "echo \"Building the application...\""},
					{Name: "mkdir build", Command: "mkdir build"},
					{Name: "touch build/info.txt", Command: "touch build/info.txt"},
				},
			},
			{
				Name:  "deploy-app",
				Needs: []string{"test-app"},
				Steps: []Step{
					{Name: "echo \"Deploying...\"", Command: "echo \"Deploying...\""},
				},
			},
			{
				Name:  "test-app",
				Needs: []string{"build-app"},
				Steps: []Step{
					{Name: "echo \"Testing the application...\"", Command: "echo \"Testing the application...\""},
					{Name: "exit 1", Command: "exit 1"},
				},
			},
		},
	}

	result, err := ParseGitLab([]byte(gitlabContent))
	if err != nil {
		t.Fatalf("ParseGitLab retornou um erro inesperado: %v", err)
	}

	// Ordenamos os jobs pela nome para garantir a consistência do teste
	sort.Slice(result.Jobs, func(i, j int) bool {
		return result.Jobs[i].Name < result.Jobs[j].Name
	})
	sort.Slice(expectedPipeline.Jobs, func(i, j int) bool {
		return expectedPipeline.Jobs[i].Name < expectedPipeline.Jobs[j].Name
	})

	if !reflect.DeepEqual(result, expectedPipeline) {
		t.Errorf("O pipeline parseado não corresponde ao esperado.\nGot: %+v\nWant: %+v", result, expectedPipeline)
	}
}
