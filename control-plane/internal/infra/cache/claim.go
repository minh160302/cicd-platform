package cache

import (
	"context"
	"fmt"
)

const (
	PipelineChannelSuccess   = "success"
	PipelineChannelFailed    = "failed"
	PipelineChannelPending   = "pending"
	PipelineChannelCancelled = "cancelled"
	PipelineChannelUnknown   = "unknown"
)

// Claim results returned by the Lua script.
const (
	ClaimResultClaimed = "CLAIMED"
	ClaimResultAttach  = "ATTACH"
	ClaimResultCached  = "CACHED"
)

// claimScript atomically inspects the exec key and decides what to do.
//
//	KEYS[1] = exec:{repo}:{sha}:{pipeline}
//	ARGV[1] = "pending"
//
//	Returns:
//	  "CLAIMED" – key was absent, cancelled, or failed -> set to pending, caller should execute
//	  "ATTACH"  – key is pending -> another run is in progress, caller should subscribe
//	  "CACHED"  – key is success -> result already exists, caller should read it
const claimScript = `
local status = redis.call("GET", KEYS[1])

if not status then
    redis.call("SET", KEYS[1], ARGV[1])
    return "CLAIMED"
end

if status == "pending" then
    return "ATTACH"
end

if status == "success" then
    return "CACHED"
end

-- cancelled or failed: reclaim
redis.call("SET", KEYS[1], ARGV[1])
return "CLAIMED"
`

// ClaimPipeline runs the atomic Lua claim against the exec key for the
// given repo, sha, and pipeline. It returns one of the ClaimResult constants.
func ClaimPipeline(ctx context.Context, c ICache, repo, sha, pipeline string) (string, error) {
	key := GenerateExecKey(repo, sha, pipeline)

	res, err := c.Eval(ctx, claimScript, []string{key}, PipelineChannelPending)
	if err != nil {
		return "", fmt.Errorf("claim script failed: %w", err)
	}

	result, ok := res.(string)
	if !ok {
		return "", fmt.Errorf("claim script returned unexpected type: %T", res)
	}

	return result, nil
}
