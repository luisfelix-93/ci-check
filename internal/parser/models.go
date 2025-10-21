package parser

type Pipeline struct {
	Name        string
	Jobs        []Job
}

type Job struct {
	Name        string
	Steps       []Step
	Needs       []string
}

type Step struct {
	Name      string
	Command   string
}