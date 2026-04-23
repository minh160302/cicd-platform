package run

import (
	"cicd/control-plane/internal/config"
	"cicd/control-plane/internal/infra/mq"
	"cicd/control-plane/internal/infra/runner"
	"cicd/control-plane/internal/models"
	"fmt"
	"log"
	"log/slog"
	"strings"
	"sync"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
)

var _ IRunService = (*RunV3Impl)(nil)

type RunV3Impl struct {
	Runner *runner.KubernetesJobCoarseProcessor // TODO: think of a way to remove this tight-coupling
	Queue  mq.IQueue
}

// Run implements [IRunService].
func (r *RunV3Impl) Run(executionOrder *models.ExecutionOrder, repository string, branch string, commit string, _ bool) error {
	if executionOrder == nil {
		return fmt.Errorf("unexpected error: execution order is null")
	}

	for _, stageOrder := range executionOrder.Stages {
		var wg sync.WaitGroup

		errs := make(chan error, len(stageOrder.Clusters))

		for _, cluster := range stageOrder.Clusters {
			wg.Add(1)

			go func(c [][]models.Job) {
				defer wg.Done()

				if err := r.runJobCluster(c, repository, branch, commit, executionOrder.Pipeline.Name, stageOrder.Name); err != nil {
					errs <- err
				}
			}(cluster)
		}

		wg.Wait()
		close(errs)

		err := aggregateErrors(errs, fmt.Sprintf("failed at stage %s", stageOrder.Name))
		if err != nil {
			return err
		}
	}

	return nil
}

// nolint:funlen
// https://kubernetes.io/docs/tasks/job/coarse-parallel-processing-work-queue/
// 1. Create k8s Job with completions value
// 2. Enqueue all CI/CD jobs in the same cluster into the queue
// 3. Wait for k8s Job completion
func (r *RunV3Impl) runJobCluster(cluster [][]models.Job, repository, branch, commit, pipelineName, stageName string) error {
	for _, parallelJobs := range cluster {
		var (
			err error
			sb  strings.Builder
		)

		workerId, err := r.Runner.Create()
		if err != nil {
			return nil
		}

		err = r.Queue.DeclareQueue(workerId)
		if err != nil {
			log.Fatalf("%s", fmt.Sprintf("rabbitmq declare queue: %s", err.Error()))
		}

		defer func() {
			if err := r.Queue.DeleteQueue(workerId); err != nil {
				log.Printf("failed to delete queue: %v", err)
			}
		}()

		slog.Debug(fmt.Sprintf("Expect %d workers", len(parallelJobs)))
		k8sJob := &batchv1.Job{
			ObjectMeta: metav1.ObjectMeta{
				Name:      workerId,
				Namespace: config.DefaultNamespace,
				Labels: map[string]string{
					"app":       "cicd-worker",
					"worker-id": workerId,
				},
			},
			Spec: batchv1.JobSpec{
				Completions:  ptr.To(int32(len(parallelJobs))),
				Parallelism:  ptr.To(int32(len(parallelJobs))),
				BackoffLimit: ptr.To(int32(0)),
				Template: corev1.PodTemplateSpec{
					ObjectMeta: metav1.ObjectMeta{
						Labels: map[string]string{
							"app":       "cicd-worker",
							"worker-id": workerId,
						},
					},
					Spec: corev1.PodSpec{
						RestartPolicy: corev1.RestartPolicyNever,
						Volumes: []corev1.Volume{
							{
								Name: "docker-socket",
								VolumeSource: corev1.VolumeSource{
									HostPath: &corev1.HostPathVolumeSource{
										Path: "/var/run/docker.sock",
										Type: ptr.To(corev1.HostPathSocket),
									},
								},
							},
							{
								Name: "tmp",
								VolumeSource: corev1.VolumeSource{
									HostPath: &corev1.HostPathVolumeSource{
										Path: "/tmp",
										Type: ptr.To(corev1.HostPathDirectory),
									},
								},
							},
						},
						Containers: []corev1.Container{
							{
								Name:  "worker",
								Image: config.WorkerImageV3,
								Env: []corev1.EnvVar{
									{
										Name:  "BROKER_URL",
										Value: r.Runner.Env.BrokerUrl,
									},
									{
										Name:  "QUEUE",
										Value: workerId,
									},
									{
										Name: "GITHUB_TOKEN",
										ValueFrom: &corev1.EnvVarSource{
											SecretKeyRef: &corev1.SecretKeySelector{
												LocalObjectReference: corev1.LocalObjectReference{
													Name: "github-secret",
												},
												Key: "GITHUB_TOKEN",
											},
										},
									},
								},
								VolumeMounts: []corev1.VolumeMount{
									{
										Name:      "docker-socket",
										MountPath: "/var/run/docker.sock",
									},
									{
										Name:      "tmp",
										MountPath: "/tmp",
									},
								},
							},
						},
					},
				},
			},
		}

		_, err = r.Runner.KubernetesClient.BatchV1().Jobs(config.DefaultNamespace).Create(r.Runner.Context, k8sJob, metav1.CreateOptions{})
		if err != nil {
			return fmt.Errorf("failed to create Kubernetes job %s: %w", workerId, err)
		}

		for _, job := range parallelJobs {
			slog.Debug(fmt.Sprintf("Start running job %s", job.Name))

			err = r.runJob(job, workerId, repository, branch, commit, pipelineName, stageName)
			if err != nil {
				sb.WriteString(err.Error())
				sb.WriteString("\n")
			}
		}

		if err != nil {
			return fmt.Errorf("failed processing job cluster: %s", sb.String())
		}

		err = r.Runner.WaitForCompletion(workerId)
		if err != nil {
			return err
		}
	}

	return nil
}

func (r *RunV3Impl) runJob(job models.Job, queue, repository, branch, commit, pipeline, stage string) error {
	return r.Runner.Run(queue, job, repository, branch, commit, pipeline, stage)
}
