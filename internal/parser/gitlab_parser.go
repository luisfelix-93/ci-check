package parser

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

var gitlabKeywords = map[string]struct{}{
	"stages":    {},
	"variables": {},
	"include":   {},
	"default":   {},
	"workflow":  {},
	"pages":     {},
}

func ParseGitLab(content []byte) (Pipeline, error) {
	var rawData map[string]interface{}
	if err := yaml.Unmarshal(content, &rawData); err != nil {
		return Pipeline{}, fmt.Errorf("erro ao fazer unmarshal do YAML do GitLab: %w", err)
	}

	pipeline := Pipeline{
		Name: "GitLab CI Pipeline",
		Jobs: []Job{},
	}

	for key, value := range rawData {
		// Se a chave não for uma palavra-chave reservada, consideramos que é um job.
		if _, isKeyword := gitlabKeywords[key]; !isKeyword {
			jobData, ok := value.(map[string]interface{})
			if !ok {
				// Ignora chaves que não são objetos, como a âncora '.test-template'
				continue
			}

			job := Job{
				Name:  key,
				Needs: parseGitLabNeeds(jobData),
				Steps: parseGitLabScript(jobData),
			}
			pipeline.Jobs = append(pipeline.Jobs, job)
		}
	}

	return pipeline, nil
}

func parseGitLabScript(jobData map[string]interface{}) []Step {
	steps := []Step{}
	rawScript, exists := jobData["script"]
	if !exists {
		return steps
	}

	scriptLines, ok := rawScript.([]interface{})
	if !ok {
		return steps
	}

	for _, line := range scriptLines {
		command, ok := line.(string)
		if ok {
			steps = append(steps, Step{
				Name:    command, // Para GitLab, o próprio comando serve como nome do passo
				Command: command,
			})
		}
	}
	return steps
}

func parseGitLabNeeds(jobData map[string]interface{}) []string {
	needs := []string{}
	rawNeeds, exists := jobData["needs"]
	if !exists {
		return needs
	}

	needsList, ok := rawNeeds.([]interface{})
	if !ok {
		return needs
	}

	for _, item := range needsList {
		need, ok := item.(string)
		if ok {
			needs = append(needs, need)
		}
	}
	return needs
}