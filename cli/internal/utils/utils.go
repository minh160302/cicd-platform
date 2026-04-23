package utils

import (
	"fmt"
	"strings"
)

func AggregateErrors(errs chan error, msg string) error {
	var allErrors []error
	for err := range errs {
		allErrors = append(allErrors, err)
	}

	if len(allErrors) > 0 {
		var sb strings.Builder
		for index, e := range allErrors {
			fmt.Fprintf(&sb, "\nError #%d: ", index+1)
			sb.WriteString(e.Error())
			sb.WriteString("\n")
		}

		return fmt.Errorf("%s: %s", msg, sb.String())
	}

	return nil
}
