package utils

import (
	"cicd/control-plane/internal/config"
	"strings"
)

func SanitizeLabel(s string) string {
	s = strings.ToLower(s)

	s = strings.ReplaceAll(s, " ", "-")
	if len(s) > config.MaxKubernetesLabelLength {
		s = s[:config.MaxKubernetesLabelLength]
	}

	return s
}
