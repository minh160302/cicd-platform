package cache

import "fmt"

// GeneratePipelineKey returns the pointer key that tracks the latest commit
// SHA for a given repo + branch + pipeline combination.
//
//	pipeline:{repo}:{branch}:{pipeline}
func GeneratePipelineKey(repo, branch, pipeline string) string {
	return fmt.Sprintf("pipeline:%s:%s:%s", repo, branch, pipeline)
}

// GenerateExecKey returns the execution key that holds the current status
// (pending, success, cancelled, failed) for a specific commit's run.
//
//	exec:{repo}:{sha}:{pipeline}
func GenerateExecKey(repo, sha, pipeline string) string {
	return fmt.Sprintf("exec:%s:%s:%s", repo, sha, pipeline)
}

// GenerateDoneChannel returns the Pub/Sub channel name that the executor
// publishes to when a run finishes, and that ATTACH callers subscribe to.
//
//	done:{repo}:{sha}:{pipeline}
func GenerateDoneChannel(repo, sha, pipeline string) string {
	return fmt.Sprintf("done:%s:%s:%s", repo, sha, pipeline)
}
