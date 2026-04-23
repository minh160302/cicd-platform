package utils

import (
	"cicd/cli/internal/model"
	"encoding/json"
	"fmt"
	"os"

	"github.com/fatih/color"
)

//nolint:errcheck
func InfoStdOutput(msg string) {
	fmt.Fprintln(os.Stdout, color.BlueString(msg))
}

//nolint:errcheck
func SuccessStdOutput(msg string) {
	fmt.Fprintln(os.Stdout, color.GreenString(msg))
}

//nolint:errcheck
func FailedStdOutput(msg string) {
	fmt.Fprintln(os.Stdout, color.RedString(msg))
}

func FormatYamlLocation(filename string, loc *model.YAMLFileLocation) string {
	if loc == nil {
		return ""
	}

	return fmt.Sprintf("%s:%d:%d", filename, loc.Line, loc.Column)
}

func PrintJSON(requestBody any) {
	jsonBytes, err := json.Marshal(requestBody)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println(string(jsonBytes))
}
