package models

import (
	"strings"
	"testing"
)

func TestArrangeClusterOrder(t *testing.T) {
	tests := []struct {
		name        string
		jobs        []Job
		wantErr     bool
		errContains string
		validate    func(t *testing.T, result [][]Job)
	}{
		{
			name: "single job",
			jobs: []Job{
				{Name: "job1"},
			},
			validate: func(t *testing.T, result [][]Job) {
				if len(result) != 1 || len(result[0]) != 1 {
					t.Errorf("expected [[job1]], got %v", result)
				}

				if result[0][0].Name != "job1" {
					t.Errorf("expected job1, got %s", result[0][0].Name)
				}
			},
		},
		{
			name: "linear chain",
			jobs: []Job{
				{Name: "job1"},
				{Name: "job2", Needs: &[]string{"job1"}},
				{Name: "job3", Needs: &[]string{"job2"}},
			},
			validate: func(t *testing.T, result [][]Job) {
				// Expected: [[job1], [job2], [job3]]
				if len(result) != 3 {
					t.Errorf("expected 3 levels, got %d", len(result))
					return
				}

				expected := []string{"job1", "job2", "job3"}

				for i, level := range result {
					if len(level) != 1 {
						t.Errorf("level %d: expected 1 job, got %d", i, len(level))
						continue
					}

					if level[0].Name != expected[i] {
						t.Errorf("level %d: expected %s, got %s", i, expected[i], level[0].Name)
					}
				}
			},
		},
		{
			name: "diamond pattern with parallel jobs",
			jobs: []Job{
				{Name: "job1"},
				{Name: "job2", Needs: &[]string{"job1"}},
				{Name: "job4", Needs: &[]string{"job1"}},
				{Name: "job3", Needs: &[]string{"job2", "job4"}},
			},
			validate: func(t *testing.T, result [][]Job) {
				// Expected: [[job1], [job2, job4], [job3]]
				if len(result) != 3 {
					t.Errorf("expected 3 levels, got %d", len(result))
					return
				}

				// Level 0: job1
				if len(result[0]) != 1 || result[0][0].Name != "job1" {
					t.Errorf("level 0: expected [job1], got %v", jobNames(result[0]))
				}

				// Level 1: job2 and job4 (parallel)
				if len(result[1]) != 2 {
					t.Errorf("level 1: expected 2 parallel jobs, got %d", len(result[1]))
				} else {
					names := jobNameSet(result[1])
					if !names["job2"] || !names["job4"] {
						t.Errorf("level 1: expected job2 and job4, got %v", jobNames(result[1]))
					}
				}

				// Level 2: job3
				if len(result[2]) != 1 || result[2][0].Name != "job3" {
					t.Errorf("level 2: expected [job3], got %v", jobNames(result[2]))
				}
			},
		},
		{
			name: "wide parallel jobs",
			jobs: []Job{
				{Name: "root"},
				{Name: "a", Needs: &[]string{"root"}},
				{Name: "b", Needs: &[]string{"root"}},
				{Name: "c", Needs: &[]string{"root"}},
				{Name: "d", Needs: &[]string{"root"}},
			},
			validate: func(t *testing.T, result [][]Job) {
				// Expected: [[root], [a, b, c, d]]
				if len(result) != 2 {
					t.Errorf("expected 2 levels, got %d", len(result))
					return
				}

				if len(result[0]) != 1 {
					t.Errorf("level 0: expected 1 job, got %d", len(result[0]))
				}

				if len(result[1]) != 4 {
					t.Errorf("level 1: expected 4 parallel jobs, got %d", len(result[1]))
				}
			},
		},
		{
			name: "multiple roots error",
			jobs: []Job{
				{Name: "job1"},
				{Name: "job2"},
			},
			wantErr:     true,
			errContains: "invalid number of cluster roots",
		},
		{
			name: "no roots error",
			jobs: []Job{
				{Name: "job1", Needs: &[]string{"job2"}},
			},
			wantErr:     true,
			errContains: "invalid number of cluster roots",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := arrangeClusterOrder(tt.jobs)

			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error containing %q, got nil", tt.errContains)
					return
				}

				if tt.errContains != "" && !strings.Contains(err.Error(), tt.errContains) {
					t.Errorf("expected error containing %q, got %q", tt.errContains, err.Error())
				}

				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if tt.validate != nil {
				tt.validate(t, result)
			}
		})
	}
}

func TestStageExecutionOrder_ComputeExecutionOrder(t *testing.T) {
	tests := []struct {
		name     string
		clusters [][]Job
		wantErr  bool
		validate func(t *testing.T, result [][][]Job)
	}{
		{
			name:     "empty clusters",
			clusters: [][]Job{},
			validate: func(t *testing.T, result [][][]Job) {
				if len(result) != 0 {
					t.Errorf("expected empty result, got %d clusters", len(result))
				}
			},
		},
		{
			name: "single cluster linear chain",
			clusters: [][]Job{
				{
					{Name: "job1"},
					{Name: "job2", Needs: &[]string{"job1"}},
				},
			},
			validate: func(t *testing.T, result [][][]Job) {
				// Expected: [[[job1], [job2]]]
				if len(result) != 1 {
					t.Errorf("expected 1 cluster, got %d", len(result))
					return
				}

				if len(result[0]) != 2 {
					t.Errorf("expected 2 levels, got %d", len(result[0]))
					return
				}

				if result[0][0][0].Name != "job1" {
					t.Errorf("level 0: expected job1, got %s", result[0][0][0].Name)
				}

				if result[0][1][0].Name != "job2" {
					t.Errorf("level 1: expected job2, got %s", result[0][1][0].Name)
				}
			},
		},
		{
			name: "multiple independent clusters",
			clusters: [][]Job{
				{
					{Name: "a1"},
					{Name: "a2", Needs: &[]string{"a1"}},
				},
				{
					{Name: "b1"},
					{Name: "b2", Needs: &[]string{"b1"}},
				},
			},
			validate: func(t *testing.T, result [][][]Job) {
				// Expected: [[[a1], [a2]], [[b1], [b2]]]
				if len(result) != 2 {
					t.Errorf("expected 2 clusters, got %d", len(result))
					return
				}

				for i, cluster := range result {
					if len(cluster) != 2 {
						t.Errorf("cluster %d: expected 2 levels, got %d", i, len(cluster))
					}
				}
			},
		},
		{
			name: "cluster with diamond pattern",
			clusters: [][]Job{
				{
					{Name: "j1"},
					{Name: "j2", Needs: &[]string{"j1"}},
					{Name: "j4", Needs: &[]string{"j1"}},
					{Name: "j3", Needs: &[]string{"j2", "j4"}},
				},
			},
			validate: func(t *testing.T, result [][][]Job) {
				// Expected: [[[j1], [j2, j4], [j3]]]
				if len(result) != 1 {
					t.Errorf("expected 1 cluster, got %d", len(result))
					return
				}

				cluster := result[0]
				if len(cluster) != 3 {
					t.Errorf("expected 3 levels, got %d", len(cluster))
					return
				}

				if len(cluster[0]) != 1 {
					t.Errorf("level 0: expected 1 job, got %d", len(cluster[0]))
				}

				if len(cluster[1]) != 2 {
					t.Errorf("level 1: expected 2 parallel jobs, got %d", len(cluster[1]))
				}

				if len(cluster[2]) != 1 {
					t.Errorf("level 2: expected 1 job, got %d", len(cluster[2]))
				}
			},
		},
		{
			name: "cluster with multiple roots returns error",
			clusters: [][]Job{
				{
					{Name: "job1"},
					{Name: "job2"},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stage := &StageExecutionOrder{Name: "test-stage"}
			err := stage.ComputeExecutionOrder(tt.clusters)

			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error, got nil")
				}

				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if tt.validate != nil {
				tt.validate(t, stage.Clusters)
			}
		})
	}
}

// Helper functions

func jobNames(jobs []Job) []string {
	names := make([]string, len(jobs))
	for i, job := range jobs {
		names[i] = job.Name
	}

	return names
}

func jobNameSet(jobs []Job) map[string]bool {
	set := make(map[string]bool)
	for _, job := range jobs {
		set[job.Name] = true
	}

	return set
}
