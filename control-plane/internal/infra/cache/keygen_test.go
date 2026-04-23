package cache

import "testing"

func TestGeneratePipelineKey(t *testing.T) {
	if got := GeneratePipelineKey("myrepo", "main", "build"); got != "pipeline:myrepo:main:build" {
		t.Fatalf("got %s", got)
	}
}

func TestGenerateExecKey(t *testing.T) {
	if got := GenerateExecKey("myrepo", "abc123", "build"); got != "exec:myrepo:abc123:build" {
		t.Fatalf("got %s", got)
	}
}

func TestGenerateDoneChannel(t *testing.T) {
	if got := GenerateDoneChannel("myrepo", "abc123", "build"); got != "done:myrepo:abc123:build" {
		t.Fatalf("got %s", got)
	}
}
