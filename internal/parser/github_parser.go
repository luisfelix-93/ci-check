package parser

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

type githubPipelineYAML struct {
	Name string             `yaml:"name"`
	Jobs map[string]jobYAML `yaml:"jobs"`
}

type jobYAML struct {
	Needs interface{} `yaml:"needs"`
	Steps []stepYAML  `yaml:"steps"`
}

type stepYAML struct {
	Name string `yaml:"name"`
	Run  string `yaml:"run"`
	Uses string `yaml:"uses"`
}

func ParseGitHubYAML(content []byte) (Pipeline, error) {
	var rawPipeLine githubPipelineYAML
	if err := yaml.Unmarshal(content, &rawPipeLine); err != nil {
		return Pipeline{}, fmt.Errorf("erro ao fazer unmarshal do YAML: %w", err)
	}

	pipeline := Pipeline{
		Name: rawPipeLine.Name,
		Jobs: []Job{},
	}

	for jobName, jobDetails := range rawPipeLine.Jobs {
		job := Job{
			Name:   jobName,
			Needs: parseNeeds(jobDetails.Needs),
			Steps: []Step{},
		}

		for _, stepDetails := range jobDetails.Steps {
			command := stepDetails.Run
			if command == "" && stepDetails.Uses != ""{
				command = "uses: " + stepDetails.Uses
			}
			step := Step{
				Name:    stepDetails.Name,
				Command: command,
			}
			job.Steps = append(job.Steps, step)
		}
		pipeline.Jobs = append(pipeline.Jobs, job)
	}

	return pipeline, nil
}

func parseNeeds(rawNeeds interface{}) []string {
	if rawNeeds == nil {
		return nil
	}

	if needList, ok := rawNeeds.([]interface{}); ok {
		needs := make([]string, len(needList))
		for i, v := range needList {
			needs[i] = fmt.Sprintf("%v", v)
		}
		return needs
	}

	if needsStr, ok := rawNeeds.(string); ok {
		return []string{needsStr}
	}

	return []string{}
}

