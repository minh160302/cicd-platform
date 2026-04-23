package model

import "gopkg.in/yaml.v3"

type YAMLFileLocation struct {
	Line   int
	Column int
}

type ConfigurationNode[T any] struct {
	Value    T
	Location *YAMLFileLocation
}

func (n *ConfigurationNode[T]) UnmarshalYAML(node *yaml.Node) error {
	n.Location = &YAMLFileLocation{Line: node.Line, Column: node.Column}
	return node.Decode(&n.Value)
}

type CICDConfig struct {
	APIVersion ConfigurationNode[string]         `yaml:"apiVersion"`
	Trigger    ConfigurationNode[[]TriggerItem]  `yaml:"trigger,omitempty"`
	Pipeline   ConfigurationNode[Pipeline]       `yaml:"pipeline"`
	Stages     ConfigurationNode[[]string]       `yaml:"stages,omitempty"`
	Jobs       map[string]ConfigurationNode[Job] `yaml:"-"`
}

type TriggerItem struct {
	Url       ConfigurationNode[string]   `yaml:"url"`
	Branch    ConfigurationNode[string]   `yaml:"branch"`
	Pipelines ConfigurationNode[[]string] `yaml:"pipelines,omitempty"`
}

type Pipeline struct {
	Name        ConfigurationNode[string] `yaml:"name"`
	Description ConfigurationNode[string] `yaml:"description,omitempty"`
}

type Job struct {
	Name   string                      `yaml:"-"`
	Stage  ConfigurationNode[string]   `yaml:"stage"`
	Image  ConfigurationNode[string]   `yaml:"image"`
	Script ConfigurationNode[Script]   `yaml:"script"`
	Needs  ConfigurationNode[[]string] `yaml:"needs,omitempty"`
}

// Script handles both string and []string formats
type Script struct {
	Commands []string
}

func (s *Script) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		s.Commands = []string{node.Value}
		return nil
	}

	return node.Decode(&s.Commands)
}

var reservedKeys = map[string]bool{
	"apiVersion": true,
	"pipeline":   true,
	"stages":     true,
	"trigger":    true,
}

func (c *CICDConfig) UnmarshalYAML(node *yaml.Node) error {
	type raw CICDConfig

	if err := node.Decode((*raw)(c)); err != nil {
		return err
	}

	c.Jobs = make(map[string]ConfigurationNode[Job])

	for i := 0; i < len(node.Content); i += 2 {
		key := node.Content[i].Value
		if reservedKeys[key] {
			continue
		}

		var job ConfigurationNode[Job]
		if err := node.Content[i+1].Decode(&job.Value); err != nil {
			return err
		}

		job.Value.Name = key
		job.Location = &YAMLFileLocation{
			Line:   node.Content[i+1].Line,
			Column: node.Content[i+1].Column,
		}
		c.Jobs[key] = job
	}

	return nil
}
