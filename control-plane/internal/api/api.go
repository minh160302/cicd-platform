package api

import (
	"cicd/control-plane/internal/config"
	"cicd/control-plane/internal/infra/cache"
	"cicd/control-plane/internal/infra/mq"
	"cicd/control-plane/internal/infra/runner"
	"cicd/control-plane/internal/infra/runner_pool"
	"cicd/control-plane/internal/metrics"
	"cicd/control-plane/internal/models"
	"cicd/control-plane/internal/service/dryrun"
	"cicd/control-plane/internal/service/run"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var _ ServerInterface = (*Server)(nil)

type Server struct {
	Ctx        context.Context
	Env        config.EnvConfig
	RunnerPool runner_pool.IRunnerPool
	DryrunV0   dryrun.Dryrun
	RunV0      run.IRunService
	RunV1      run.IRunService
	RunV2      run.IRunService
	RunV3      run.IRunService
	Cache      cache.ICache
}

// nolint:funlen
func NewServer(
	ctx context.Context, env config.EnvConfig,
	rabbitmqQueue *mq.RabbitmqQueue,
	redisCache *cache.RedisCache,
) Server {
	var err error

	workerEnv := runner.WorkerEnv{
		GithubToken: env.GithubToken,
		MinioUrl:    env.MinioUrl,
	}

	kubernetesClient, err := runner.ConnectToK8s()
	if err != nil {
		log.Fatalf("%s", fmt.Sprintf("k8s client connection: %s", err.Error()))
	}

	dockerRunner, err := runner.NewDockerClient(ctx, workerEnv)
	if err != nil {
		log.Fatalf("%s", fmt.Sprintf("docker runner: %s", err.Error()))
	}

	reusableDockerRunner, err := runner.NewReusableDockerClient(ctx, workerEnv)
	if err != nil {
		log.Fatalf("%s", fmt.Sprintf("reusable docker runner: %s", err.Error()))
	}

	runnerPool := runner_pool.NewManager(reusableDockerRunner, runner_pool.PoolConfig{
		IdleTTL:      config.RUNNER_POOL_IDLE_TTL,
		ReapInterval: config.RUNNER_POOL_REAP_INTERVAL,
		MaxWorkers:   config.RUNNER_POOL_MAX_WORKERS,
	})

	if err := runnerPool.Start(ctx); err != nil {
		log.Fatalf("Start runner pool failed: %v", err)
	}

	k8sJobRunner, err := runner.NewKubernetesJobClient(ctx, workerEnv, kubernetesClient)
	if err != nil {
		log.Fatalf("%s", fmt.Sprintf("K8s Job runner: %s", err.Error()))
	}

	k8sJobCoarseProcessor, err := runner.NewKubernetesJobCoarseProcessor(ctx, env, kubernetesClient, rabbitmqQueue)
	if err != nil {
		log.Fatalf("%s", fmt.Sprintf("k8s job coarse processor: %s", err.Error()))
	}

	return Server{
		Ctx:        ctx,
		Env:        env,
		RunnerPool: runnerPool,
		Cache:      redisCache,
		DryrunV0:   &dryrun.DryrunV0Impl{},
		RunV0: &run.RunV0Impl{
			Runner: dockerRunner,
		},
		RunV1: &run.RunV1Impl{
			RunnerPool: runnerPool,
			Ctx:        ctx,
		},
		RunV2: &run.RunV2Impl{
			Ctx:    ctx,
			Runner: k8sJobRunner,
			Cache:  redisCache,
		},
		RunV3: &run.RunV3Impl{
			Runner: k8sJobCoarseProcessor,
			Queue:  rabbitmqQueue,
		},
	}
}

// (GET /health)
func (Server) GetHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("OK"))
}

// (GET /metrics)
func (Server) GetMetrics(w http.ResponseWriter, r *http.Request) {
	promhttp.Handler().ServeHTTP(w, r)
}

// (GET /v0/dryrun)
func (s Server) GetV0Dryrun(w http.ResponseWriter, r *http.Request) {
	var (
		body models.RunConfiguration
		err  error
	)

	if err = json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	executionOrder, err := s.DryrunV0.GetExecutionOrder(body)

	w.Header().Set("Content-Type", "application/json")

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(models.ErrorResponse{
			Message: fmt.Sprintf("dryrun error: %v", err),
		})

		return
	}

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(executionOrder)
}

// (POST /v0/run)
func (s Server) PostV0Run(w http.ResponseWriter, r *http.Request) {
	var (
		body models.PostV0RunJSONRequestBody
		err  error
	)

	if err = json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	executionOrder, err := s.DryrunV0.GetExecutionOrder(body.Configuration)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(models.ErrorResponse{
			Message: fmt.Sprintf("get execution order error: %v", err),
		})

		return
	}

	start := time.Now()
	err = s.RunV0.Run(executionOrder, body.Repository, body.Branch, body.Commit, false)
	duration := time.Since(start).Seconds()

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(models.ErrorResponse{
			Message: fmt.Sprintf("run error: %v", err),
		})

		metrics.CicdRuns.WithLabelValues(body.Repository, body.Configuration.Pipeline.Name, "failed", body.Configuration.ApiVersion).Inc()

		return
	}

	metrics.CicdDuration.WithLabelValues(body.Repository, body.Configuration.Pipeline.Name, body.Configuration.ApiVersion).Observe(duration)
	metrics.CicdRuns.WithLabelValues(body.Repository, body.Configuration.Pipeline.Name, "success", body.Configuration.ApiVersion).Inc()

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"message": "Pipeline run successfully.",
	})
}

// (POST /v1/run)
func (s Server) PostV1Run(w http.ResponseWriter, r *http.Request) {
	var (
		body models.PostV1RunJSONRequestBody
		err  error
	)

	if err = json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	executionOrder, err := s.DryrunV0.GetExecutionOrder(body.Configuration)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(models.ErrorResponse{
			Message: fmt.Sprintf("get execution order error: %v", err),
		})

		return
	}

	start := time.Now()
	err = s.RunV1.Run(executionOrder, body.Repository, body.Branch, body.Commit, false)
	duration := time.Since(start).Seconds()

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(models.ErrorResponse{
			Message: fmt.Sprintf("run error: %v", err),
		})

		metrics.CicdRuns.WithLabelValues(body.Repository, body.Configuration.Pipeline.Name, "failed", body.Configuration.ApiVersion).Inc()

		return
	}

	metrics.CicdDuration.WithLabelValues(body.Repository, body.Configuration.Pipeline.Name, body.Configuration.ApiVersion).Observe(duration)
	metrics.CicdRuns.WithLabelValues(body.Repository, body.Configuration.Pipeline.Name, "success", body.Configuration.ApiVersion).Inc()

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"message": "Pipeline run successfully.",
	})
}

// (POST /v2/run)
func (s Server) PostV2Run(w http.ResponseWriter, r *http.Request, params models.PostV2RunParams) {
	var (
		body     models.PostV2RunJSONRequestBody
		useCache bool
		err      error
	)

	if params.UseCache == nil {
		useCache = false
	} else {
		useCache = *params.UseCache
	}

	if err = json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	executionOrder, err := s.DryrunV0.GetExecutionOrder(body.Configuration)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(models.ErrorResponse{
			Message: fmt.Sprintf("get execution order error: %v", err),
		})

		return
	}

	start := time.Now()
	err = s.RunV2.Run(executionOrder, body.Repository, body.Branch, body.Commit, useCache)
	duration := time.Since(start).Seconds()

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(models.ErrorResponse{
			Message: fmt.Sprintf("run error: %v", err),
		})

		metrics.CicdRuns.WithLabelValues(body.Repository, body.Configuration.Pipeline.Name, "failed", body.Configuration.ApiVersion).Inc()

		return
	}

	metrics.CicdDuration.WithLabelValues(body.Repository, body.Configuration.Pipeline.Name, body.Configuration.ApiVersion).Observe(duration)
	metrics.CicdRuns.WithLabelValues(body.Repository, body.Configuration.Pipeline.Name, "success", body.Configuration.ApiVersion).Inc()

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"message": "Pipeline run successfully.",
	})
}

// (POST /v3/run)
func (s Server) PostV3Run(w http.ResponseWriter, r *http.Request) {
	var (
		body models.PostV3RunJSONRequestBody
		err  error
	)

	if err = json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	executionOrder, err := s.DryrunV0.GetExecutionOrder(body.Configuration)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(models.ErrorResponse{
			Message: fmt.Sprintf("get execution order error: %v", err),
		})

		return
	}

	start := time.Now()
	err = s.RunV3.Run(executionOrder, body.Repository, body.Branch, body.Commit, false)
	duration := time.Since(start).Seconds()

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(models.ErrorResponse{
			Message: fmt.Sprintf("run error: %v", err),
		})

		metrics.CicdRuns.WithLabelValues(body.Repository, body.Configuration.Pipeline.Name, "failed", body.Configuration.ApiVersion).Inc()

		return
	}

	metrics.CicdDuration.WithLabelValues(body.Repository, body.Configuration.Pipeline.Name, body.Configuration.ApiVersion).Observe(duration)
	metrics.CicdRuns.WithLabelValues(body.Repository, body.Configuration.Pipeline.Name, "success", body.Configuration.ApiVersion).Inc()

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"message": "Pipeline run successfully.",
	})
}

// PostV0CacheVerify implements [ServerInterface].
func (s Server) PostV0CacheVerify(w http.ResponseWriter, r *http.Request) {
	var (
		body models.CacheVerifyRequestBody
		err  error
	)

	if err = json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	isLatest, err := cache.VerifyCachedLatestCommit(s.Ctx, s.Cache, body)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(models.ErrorResponse{
			Message: fmt.Sprintf("verify cache error: %v", err),
		})

		return
	}

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(models.CacheVerifyResponse{
		IsLatest: isLatest,
	})
}
