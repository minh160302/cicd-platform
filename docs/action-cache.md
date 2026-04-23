# CI/CD Action Cache

## Purpose

The CI/CD Action Cache prevents duplicate pipeline executions for the same `(repo, commit, pipeline)`.

## Cache Model

Two Redis key types are used:

- `pipeline:{repo}:{branch}:{pipeline}`
  Stores the latest commit SHA pointer for a branch pipeline.
- `exec:{repo}:{commit}:{pipeline}`
  Stores execution state and result for a specific commit pipeline.

State in `exec` can be:

- `pending`: currently running
- `success`: finished successfully with cached result
- `failed`: finished with failure
- `cancelled`: run was superseded by a newer commit

## End-to-End Flow

1. CLI builds dependency order between multiple repositories and checks `/cache/verify` API to decide `useCache`.
2. CLI calls `/run` API with `(repo, branch, pipeline, useCache)`.
3. Control Plane updates `pipeline:{repo}:{branch}:{pipeline}` to the target commit.
4. A Redis Lua claim script atomically inspects `exec:{repo}:{commit}:{pipeline}` and returns one of:
   - `CLAIMED`: caller should execute
   - `ATTACH`: another run is already pending; caller should wait
   - `CACHED`: terminal result already exists; caller should return cached output

If `useCache=false`, Control Plane first clears stale keys before updating the pipeline pointer.

## Execution Paths

- **CLAIMED**
  Control Plane starts execution. Before finalizing, it re-checks whether the commit is still the latest via the pipeline pointer:
  - Still latest: set `exec` to `success`, publish `done:{repo}:{sha}:{pipeline}`, return result.
  - Superseded: set `exec` to `cancelled`, publish done event, return cancelled.

- **ATTACH**
  Control Plane subscribes to `done:{repo}:{sha}:{pipeline}` and waits.
  If already finished when re-checked, it reads terminal state directly from `exec` and returns immediately.

- **CACHED**
  Control Plane reads result from `exec` and returns instantly without re-execution.

## Why This Works

- Atomic Lua claim prevents duplicate workers for the same commit pipeline.
- Branch-level pipeline pointer ensures old runs can be marked cancelled when a newer commit arrives.
- Pub/Sub allows concurrent callers to attach to the same in-flight run instead of starting new ones.
- Cached terminal state enables fast repeated requests.

## Diagram

The following diagram shows the implementation design of the action cache. Pieces of logic which belong to the same code layer
are represented in the same color.

- **Green**: CLI
- **Blue**: Control Plane
- **Red**: Redis
- **Yellow** (2 shades): State managed by the Lua scripts
- **Purple**: Outputs
- **No color**: Conditions

```mermaid
flowchart TD
    CLI_START["CLI invoked with
    (repo, branch, pipeline)"]

    BUILD_GRAPH["Build dependency graph
    between repositories"]

    FOREACH["For each repo in graph"]

    CACHE_VERIFY["POST /cache/verify
    Check if cached commit in Redis
    is still latest on branch"]

    CACHE_DECISION{"Cached commit
    still latest?"}

    USE_CACHE_TRUE["useCache = true"]
    USE_CACHE_FALSE["useCache = false"]

    TRIGGER["POST /run
    (repo, branch, pipeline, useCache)"]

    CHECK_USE_CACHE{"useCache?"}

    CLEAR_CACHE["Clear cache keys in Redis:
    DEL pipeline:{repo}:{branch}:{pipeline}
    DEL exec:{repo}:{commit}:{pipeline}"]

    UPDATE_PTR["Update pipeline key
    pipeline:{repo}:{branch}:{pipeline} → {commit_sha}"]

    LUA["Lua claim script (atomic)
    on exec:{repo}:{sha}:{pipeline}"]

    NO_ENTRY{"No entry?"}
    CHECK_STATUS{"Check status"}

    PENDING["Status: pending
    (another run in progress)"]
    CANCELLED["Status: cancelled"]
    FAILED["Status: failed"]
    SUCCESS["Status: success"]

    CLAIM["Overwrite → pending
    Return: CLAIMED"]
    CLAIM_NEW["Set → pending
    Return: CLAIMED"]
    RETURN_ATTACH["Return: ATTACH"]
    RETURN_CACHED["Return: CACHED"]

    EXECUTE["Begin pipeline execution"]

    CHECK_LATEST{"Check pipeline key:
    still latest commit?"}

    COMPLETE["Pipeline finishes"]
    UPLOAD["Upload artifacts & logs to MinIO"]
    SET_SUCCESS["SET exec key → success"]
    PUBLISH_DONE["PUBLISH done:{repo}:{sha}:{pipeline}
    → result payload"]
    RETURN_RESULT["Return result to CLI"]

    SUPERSEDED["Newer commit detected"]
    SET_CANCELLED["SET exec key → cancelled"]
    PUBLISH_CANCEL["PUBLISH done:{repo}:{sha}:{pipeline}
    → cancelled payload"]
    RETURN_CANCEL["Return cancelled to CLI"]

    SUBSCRIBE["SUBSCRIBE done:{repo}:{sha}:{pipeline}"]
    RECHECK{"Re-check exec key:
    still pending?"}
    ALREADY_DONE["Status is terminal"]
    WAIT["Block until message arrives"]
    GOT_MSG["Received Pub/Sub message"]
    ATTACH_EXIT["Return result or cancelled to CLI"]

    CACHED_GET["GET exec key → cached result"]
    CACHED_RETURN["Return cached result to CLI
    (no execution, instant)"]

    CLI_START --> BUILD_GRAPH --> FOREACH --> CACHE_VERIFY --> CACHE_DECISION

    CACHE_DECISION -->|"Yes (up to date)"| USE_CACHE_TRUE
    CACHE_DECISION -->|"No (outdated)"| USE_CACHE_FALSE

    USE_CACHE_FALSE --> TRIGGER
    USE_CACHE_TRUE --> TRIGGER

    TRIGGER --> CHECK_USE_CACHE

    CHECK_USE_CACHE -->|"false"| CLEAR_CACHE --> UPDATE_PTR
    CHECK_USE_CACHE -->|"true"| UPDATE_PTR

    UPDATE_PTR --> LUA --> NO_ENTRY

    NO_ENTRY -->|Yes| CLAIM_NEW
    NO_ENTRY -->|No| CHECK_STATUS

    CHECK_STATUS --> PENDING
    CHECK_STATUS --> CANCELLED
    CHECK_STATUS --> FAILED
    CHECK_STATUS --> SUCCESS

    PENDING --> RETURN_ATTACH
    CANCELLED --> CLAIM
    FAILED --> CLAIM
    SUCCESS --> RETURN_CACHED

    CLAIM_NEW --> EXECUTE
    CLAIM --> EXECUTE

    EXECUTE --> CHECK_LATEST

    CHECK_LATEST -->|"Yes (still current)"| COMPLETE
    CHECK_LATEST -->|"No (superseded)"| SUPERSEDED

    COMPLETE --> UPLOAD --> SET_SUCCESS --> PUBLISH_DONE --> RETURN_RESULT

    SUPERSEDED --> SET_CANCELLED --> PUBLISH_CANCEL --> RETURN_CANCEL

    RETURN_ATTACH --> SUBSCRIBE --> RECHECK

    RECHECK -->|"Yes (still pending)"| WAIT
    RECHECK -->|"No (already finished)"| ALREADY_DONE

    WAIT --> GOT_MSG --> ATTACH_EXIT
    ALREADY_DONE --> CACHED_GET --> ATTACH_EXIT

    RETURN_CACHED --> CACHED_GET --> CACHED_RETURN

    %% CLI (green)
    style CLI_START fill:#5cb85c,stroke:#3d8b3d,color:#fff
    style BUILD_GRAPH fill:#5cb85c,stroke:#3d8b3d,color:#fff
    style FOREACH fill:#5cb85c,stroke:#3d8b3d,color:#fff
    style CACHE_VERIFY fill:#5cb85c,stroke:#3d8b3d,color:#fff
    style USE_CACHE_TRUE fill:#5cb85c,stroke:#3d8b3d,color:#fff
    style USE_CACHE_FALSE fill:#5cb85c,stroke:#3d8b3d,color:#fff

    %% Control-plane (light blue)
    style TRIGGER fill:#5bc0de,stroke:#31a5c7,color:#fff
    style EXECUTE fill:#5bc0de,stroke:#31a5c7,color:#fff
    style COMPLETE fill:#5bc0de,stroke:#31a5c7,color:#fff
    style UPLOAD fill:#5bc0de,stroke:#31a5c7,color:#fff
    style SUPERSEDED fill:#5bc0de,stroke:#31a5c7,color:#fff
    style WAIT fill:#5bc0de,stroke:#31a5c7,color:#fff
    style GOT_MSG fill:#5bc0de,stroke:#31a5c7,color:#fff
    style ALREADY_DONE fill:#5bc0de,stroke:#31a5c7,color:#fff

    %% Redis (red)
    style CLEAR_CACHE fill:#d9534f,stroke:#b52b27,color:#fff
    style UPDATE_PTR fill:#d9534f,stroke:#b52b27,color:#fff
    style LUA fill:#d9534f,stroke:#b52b27,color:#fff
    style SET_SUCCESS fill:#d9534f,stroke:#b52b27,color:#fff
    style SET_CANCELLED fill:#d9534f,stroke:#b52b27,color:#fff
    style PUBLISH_DONE fill:#d9534f,stroke:#b52b27,color:#fff
    style PUBLISH_CANCEL fill:#d9534f,stroke:#b52b27,color:#fff
    style SUBSCRIBE fill:#d9534f,stroke:#b52b27,color:#fff
    style CACHED_GET fill:#d9534f,stroke:#b52b27,color:#fff

    %% Lua script - status states (light yellow)
    style PENDING fill:#f9e154,stroke:#c4b033,color:#333
    style CANCELLED fill:#f9e154,stroke:#c4b033,color:#333
    style FAILED fill:#f9e154,stroke:#c4b033,color:#333
    style SUCCESS fill:#f9e154,stroke:#c4b033,color:#333

    %% Lua script - return values (darker yellow/amber)
    style CLAIM fill:#e8a838,stroke:#b07d1a,color:#fff
    style CLAIM_NEW fill:#e8a838,stroke:#b07d1a,color:#fff
    style RETURN_ATTACH fill:#e8a838,stroke:#b07d1a,color:#fff
    style RETURN_CACHED fill:#e8a838,stroke:#b07d1a,color:#fff

    %% Output (purple)
    style RETURN_RESULT fill:#9b59b6,stroke:#7d3c98,color:#fff
    style RETURN_CANCEL fill:#9b59b6,stroke:#7d3c98,color:#fff
    style ATTACH_EXIT fill:#9b59b6,stroke:#7d3c98,color:#fff
    style CACHED_RETURN fill:#9b59b6,stroke:#7d3c98,color:#fff
```
