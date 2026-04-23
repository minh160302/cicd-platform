package runner

import (
	"cicd/control-plane/internal/config"
	"cicd/control-plane/internal/models"
	"cicd/control-plane/internal/utils"
	"context"
	"fmt"
	"io"
	"os"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/utils/ptr"
)

var (
	TTLSecondsAfterFinished = 3600
)

var _ IRunner = (*KubernetesJobClient)(nil)

type KubernetesJobClient struct {
	Client  *kubernetes.Clientset
	Context context.Context
	Env     WorkerEnv
}

func NewKubernetesJobClient(ctx context.Context, env WorkerEnv, k8sClient *kubernetes.Clientset) (*KubernetesJobClient, error) {
	return &KubernetesJobClient{
		Client:  k8sClient,
		Context: ctx,
		Env:     env,
	}, nil
}

// Create implements [IRunner].
func (k *KubernetesJobClient) Create() (string, error) {
	return fmt.Sprintf("worker-v2-%s", utils.ShortUUID()), nil
}

// Delete implements [IRunner].
func (k *KubernetesJobClient) Delete(workerId string) error {
	propagation := metav1.DeletePropagationForeground

	err := k.Client.BatchV1().Jobs(config.DefaultNamespace).Delete(k.Context, workerId, metav1.DeleteOptions{
		PropagationPolicy: &propagation,
	})
	if err != nil {
		return fmt.Errorf("failed to delete job %s: %w", workerId, err)
	}

	return nil
}

// ReadLogs implements [IRunner].
// nolint:errcheck
func (k *KubernetesJobClient) ReadLogs(workerId string) error {
	pods, err := k.Client.CoreV1().Pods(config.DefaultNamespace).List(k.Context, metav1.ListOptions{
		LabelSelector: fmt.Sprintf("worker-id=%s", workerId),
	})
	if err != nil {
		return fmt.Errorf("failed to list pods: %w", err)
	}

	if len(pods.Items) == 0 {
		return fmt.Errorf("no pods found for job %s", workerId)
	}

	pod := pods.Items[0]
	req := k.Client.CoreV1().Pods(config.DefaultNamespace).GetLogs(pod.Name, &corev1.PodLogOptions{
		Follow: true,
	})

	stream, err := req.Stream(k.Context)
	if err != nil {
		return fmt.Errorf("failed to get log stream: %w", err)
	}
	defer stream.Close()

	_, err = io.Copy(os.Stdout, stream)

	return err
}

// Run implements [IRunner].
// nolint:funlen
func (k *KubernetesJobClient) Run(workerId string, job models.Job, repository, branch, commit, pipelineName, stageName string) error {
	payload, err := constructWorkerPayload(job, repository, branch, commit, pipelineName, stageName)
	if err != nil {
		return err
	}

	k8sJob := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      workerId,
			Namespace: config.DefaultNamespace,
			Labels: map[string]string{
				"app":                "cicd-worker",
				"worker-id":          workerId,
				"cicd-pipeline-name": utils.SanitizeLabel(pipelineName),
				"cicd-stage-name":    utils.SanitizeLabel(stageName),
				"cicd-job-name":      utils.SanitizeLabel(job.Name),
			},
		},
		Spec: batchv1.JobSpec{
			BackoffLimit:            ptr.To(int32(0)),
			TTLSecondsAfterFinished: ptr.To(int32(TTLSecondsAfterFinished)),
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{
						"app":                "cicd-worker",
						"worker-id":          workerId,
						"cicd-pipeline-name": utils.SanitizeLabel(pipelineName),
						"cicd-stage-name":    utils.SanitizeLabel(stageName),
						"cicd-job-name":      utils.SanitizeLabel(job.Name),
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
							Name:            "worker",
							Image:           config.WorkerImageV5,
							// ImagePullPolicy: corev1.PullAlways,
							Args: []string{payload},
							Env: []corev1.EnvVar{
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
								{
									Name:  "MINIO_URL",
									Value: k.Env.MinioUrl,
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

	_, err = k.Client.BatchV1().Jobs(config.DefaultNamespace).Create(k.Context, k8sJob, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("failed to create job %s: %w", workerId, err)
	}

	err = k.WaitForCompletion(workerId)
	if err != nil {
		return err
	}

	return nil
}

// Blocks until the job completes or fails.
func (k *KubernetesJobClient) WaitForCompletion(workerId string) error {
	watch, err := k.Client.BatchV1().Jobs(config.DefaultNamespace).Watch(k.Context, metav1.ListOptions{
		LabelSelector: fmt.Sprintf("worker-id=%s", workerId),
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

		// Job finished (either success or failure)
		if job.Status.Succeeded > 0 || job.Status.Failed > 0 {
			break
		}
	}

	// Check worker container exit code
	pods, err := k.Client.CoreV1().Pods(config.DefaultNamespace).List(k.Context, metav1.ListOptions{
		LabelSelector: fmt.Sprintf("worker-id=%s", workerId),
	})
	if err != nil {
		return fmt.Errorf("failed to list pods: %w", err)
	}

	if len(pods.Items) == 0 {
		return fmt.Errorf("no pods found for job %s", workerId)
	}

	for _, cs := range pods.Items[0].Status.ContainerStatuses {
		if cs.Name == "worker" && cs.State.Terminated != nil {
			if cs.State.Terminated.ExitCode != 0 {
				return fmt.Errorf("worker failed with exit code %d", cs.State.Terminated.ExitCode)
			}

			return nil
		}
	}

	return fmt.Errorf("could not determine job status for %s", workerId)
}
