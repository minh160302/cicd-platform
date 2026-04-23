package runner

import (
	"cicd/control-plane/internal/config"
	"cicd/control-plane/internal/infra/mq"
	"cicd/control-plane/internal/models"
	"cicd/control-plane/internal/utils"
	"context"
	"fmt"
	"log/slog"

	batchv1 "k8s.io/api/batch/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

var _ IRunner = (*KubernetesJobCoarseProcessor)(nil)

type KubernetesJobCoarseProcessor struct {
	KubernetesClient *kubernetes.Clientset
	Queue            *mq.RabbitmqQueue
	Context          context.Context
	Env              config.EnvConfig
}

func NewKubernetesJobCoarseProcessor(ctx context.Context, env config.EnvConfig, k8sClient *kubernetes.Clientset, queue *mq.RabbitmqQueue) (*KubernetesJobCoarseProcessor, error) {
	return &KubernetesJobCoarseProcessor{
		KubernetesClient: k8sClient,
		Queue:            queue,
		Context:          ctx,
		Env:              env,
	}, nil
}

// Create implements [IRunner].
// nolint:funlen
func (k *KubernetesJobCoarseProcessor) Create() (string, error) {
	return fmt.Sprintf("worker-v3-%s", utils.ShortUUID()), nil
}

// Delete implements [IRunner].
func (k *KubernetesJobCoarseProcessor) Delete(workerId string) error {
	panic("unimplemented")
}

// ReadLogs implements [IRunner].
func (k *KubernetesJobCoarseProcessor) ReadLogs(workerId string) error {
	panic("unimplemented")
}

// Run implements [IRunner].
func (k *KubernetesJobCoarseProcessor) Run(queue string, job models.Job, repository string, branch string, commit string, pipeline string, stage string) error {
	payload, err := constructWorkerPayload(job, repository, branch, commit, pipeline, stage)
	if err != nil {
		return err
	}

	err = k.Queue.Publish(queue, &mq.Message{
		Payload: payload,
		Headers: make(map[string]string),
	})

	return err
}

// WaitForCompletion implements [IRunner].
// nolint:funlen
func (k *KubernetesJobCoarseProcessor) WaitForCompletion(workerId string) error {
	labelSelector := fmt.Sprintf("worker-id=%s", workerId)

	// First check if job already completed
	jobs, err := k.KubernetesClient.BatchV1().Jobs(config.DefaultNamespace).List(k.Context, metav1.ListOptions{
		LabelSelector: labelSelector,
	})
	if err != nil {
		return fmt.Errorf("failed to list jobs: %w", err)
	}

	if len(jobs.Items) == 0 {
		return fmt.Errorf("no job found for worker %s", workerId)
	}

	job := &jobs.Items[0]

	// Only watch if not already complete
	if job.Status.Succeeded == 0 && job.Status.Failed == 0 {
		watch, err := k.KubernetesClient.BatchV1().Jobs(config.DefaultNamespace).Watch(k.Context, metav1.ListOptions{
			LabelSelector: labelSelector,
		})
		if err != nil {
			return fmt.Errorf("failed to watch job %s: %w", workerId, err)
		}
		defer watch.Stop()

		for event := range watch.ResultChan() {
			job, ok := event.Object.(*batchv1.Job)
			if !ok {
				continue
			}

			// Job is fully done when no pods are active AND at least one outcome recorded
			if job.Status.Active == 0 && (job.Status.Succeeded > 0 || job.Status.Failed > 0) {
				break
			}
		}
	}

	// Check ALL worker containers across ALL pods
	pods, err := k.KubernetesClient.CoreV1().Pods(config.DefaultNamespace).List(k.Context, metav1.ListOptions{
		LabelSelector: labelSelector, // Make sure pod template also has this label!
	})
	if err != nil {
		return fmt.Errorf("failed to list pods: %w", err)
	}

	if len(pods.Items) == 0 {
		return fmt.Errorf("no pods found for job %s", workerId)
	}

	for _, pod := range pods.Items {
		found := false

		for _, cs := range pod.Status.ContainerStatuses {
			if cs.Name == "worker" {
				found = true

				if cs.State.Terminated == nil {
					return fmt.Errorf("worker container in pod %s not terminated", pod.Name)
				}

				slog.Debug("pod status", "pod", pod.Name, "exitCode", cs.State.Terminated.ExitCode)

				if cs.State.Terminated.ExitCode != 0 {
					return fmt.Errorf("worker in pod %s failed with exit code %d", pod.Name, cs.State.Terminated.ExitCode)
				}

				break // Found worker in this pod, move to next pod
			}
		}

		if !found {
			return fmt.Errorf("no worker container found in pod %s", pod.Name)
		}
	}

	return nil
}
