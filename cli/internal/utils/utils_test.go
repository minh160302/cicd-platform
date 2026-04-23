package utils

import (
	"errors"
	"strings"
	"testing"
)

func TestAggregateErrors(t *testing.T) {
	t.Run("no errors", func(t *testing.T) {
		ch := make(chan error)
		close(ch)

		if err := AggregateErrors(ch, "fail"); err != nil {
			t.Fatalf("expected nil, got %v", err)
		}
	})

	t.Run("with errors", func(t *testing.T) {
		ch := make(chan error, 2)
		ch <- errors.New("bad")

		ch <- errors.New("worse")

		close(ch)

		err := AggregateErrors(ch, "boom")
		if err == nil {
			t.Fatal("expected error")
		}

		for _, want := range []string{"boom", "Error #1", "bad", "Error #2", "worse"} {
			if !strings.Contains(err.Error(), want) {
				t.Fatalf("missing %q in: %s", want, err)
			}
		}
	})
}
