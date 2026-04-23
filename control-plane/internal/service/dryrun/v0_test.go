package dryrun

import (
	"cicd/control-plane/internal/models"
	"slices"
	"sort"
	"testing"
)

func TestDryrunV0Impl_GetExecutionOrder(t *testing.T) {
	tests := []struct {
		name     string
		body     models.RunConfiguration
		wantErr  bool
		validate func(t *testing.T, result *models.ExecutionOrder)
	}{
		{
			name: "empty stages",
			body: models.RunConfiguration{
				Pipeline: models.Pipeline{Name: "test-pipeline"},
				Stages:   []models.Stage{},
			},
		},
		{
			name: "single stage with linear dependency",
			body: models.RunConfiguration{
				Pipeline: models.Pipeline{Name: "test-pipeline"},
				Stages: []models.Stage{
					{
						Name: "stage1",
						Jobs: []models.Job{
							{Name: "job1"},
							{Name: "job2", Needs: ptr([]string{"job1"})},
						},
					},
				},
			},
			validate: func(t *testing.T, result *models.ExecutionOrder) {
				if len(result.Stages) != 1 {
					t.Errorf("expected 1 stage, got %d", len(result.Stages))
					return
				}
				// 1 cluster with 2 levels: [[job1], [job2]]
				if len(result.Stages[0].Clusters) != 1 {
					t.Errorf("expected 1 cluster, got %d", len(result.Stages[0].Clusters))
					return
				}

				cluster := result.Stages[0].Clusters[0]
				if len(cluster) != 2 {
					t.Errorf("expected 2 levels, got %d", len(cluster))
				}
			},
		},
		{
			name: "diamond dependency pattern",
			body: models.RunConfiguration{
				Pipeline: models.Pipeline{Name: "test-pipeline"},
				Stages: []models.Stage{
					{
						Name: "stage1",
						Jobs: []models.Job{
							{Name: "j1"},
							{Name: "j2", Needs: ptr([]string{"j1"})},
							{Name: "j4", Needs: ptr([]string{"j1"})},
							{Name: "j3", Needs: ptr([]string{"j2", "j4"})},
						},
					},
				},
			},
			validate: func(t *testing.T, result *models.ExecutionOrder) {
				cluster := result.Stages[0].Clusters[0]
				// Expected: [[j1], [j2, j4], [j3]]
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
			name: "multiple independent clusters",
			body: models.RunConfiguration{
				Pipeline: models.Pipeline{Name: "test-pipeline"},
				Stages: []models.Stage{
					{
						Name: "stage1",
						Jobs: []models.Job{
							{Name: "a1"},
							{Name: "a2", Needs: ptr([]string{"a1"})},
							{Name: "b1"},
							{Name: "b2", Needs: ptr([]string{"b1"})},
						},
					},
				},
			},
			validate: func(t *testing.T, result *models.ExecutionOrder) {
				if len(result.Stages[0].Clusters) != 2 {
					t.Errorf("expected 2 clusters, got %d", len(result.Stages[0].Clusters))
				}
			},
		},
		{
			name: "cycle returns error",
			body: models.RunConfiguration{
				Pipeline: models.Pipeline{Name: "test-pipeline"},
				Stages: []models.Stage{
					{
						Name: "stage1",
						Jobs: []models.Job{
							{Name: "job1", Needs: ptr([]string{"job2"})},
							{Name: "job2", Needs: ptr([]string{"job1"})},
						},
					},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := &DryrunV0Impl{}
			result, err := d.GetExecutionOrder(tt.body)

			if (err != nil) != tt.wantErr {
				t.Errorf("GetExecutionOrder() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && tt.validate != nil {
				tt.validate(t, result)
			}
		})
	}
}

func TestUnion(t *testing.T) {
	tests := []struct {
		name     string
		jobs     []models.Job
		expected [][]string
	}{
		{
			name:     "empty jobs",
			jobs:     []models.Job{},
			expected: [][]string{},
		},
		{
			name: "single job no dependencies",
			jobs: []models.Job{
				{Name: "build"},
			},
			expected: [][]string{{"build"}},
		},
		{
			name: "multiple independent jobs",
			jobs: []models.Job{
				{Name: "build"},
				{Name: "lint"},
				{Name: "test"},
			},
			expected: [][]string{{"build"}, {"lint"}, {"test"}},
		},
		{
			name: "two jobs in one cluster",
			jobs: []models.Job{
				{Name: "build"},
				{Name: "test", Needs: ptr([]string{"build"})},
			},
			expected: [][]string{{"build", "test"}},
		},
		{
			name: "chain of dependencies",
			jobs: []models.Job{
				{Name: "build"},
				{Name: "test", Needs: ptr([]string{"build"})},
				{Name: "deploy", Needs: ptr([]string{"test"})},
			},
			expected: [][]string{{"build", "deploy", "test"}},
		},
		{
			name: "multiple clusters",
			jobs: []models.Job{
				{Name: "build"},
				{Name: "test", Needs: ptr([]string{"build"})},
				{Name: "lint"},
				{Name: "format", Needs: ptr([]string{"lint"})},
			},
			expected: [][]string{{"build", "test"}, {"format", "lint"}},
		},
		{
			name: "diamond dependency",
			jobs: []models.Job{
				{Name: "build"},
				{Name: "test-unit", Needs: ptr([]string{"build"})},
				{Name: "test-integration", Needs: ptr([]string{"build"})},
				{Name: "deploy", Needs: ptr([]string{"test-unit", "test-integration"})},
			},
			expected: [][]string{{"build", "deploy", "test-integration", "test-unit"}},
		},
		{
			name: "job with multiple needs merges clusters",
			jobs: []models.Job{
				{Name: "a"},
				{Name: "b"},
				{Name: "c", Needs: ptr([]string{"a", "b"})},
			},
			expected: [][]string{{"a", "b", "c"}},
		},
		{
			name: "lexicographical root selection",
			jobs: []models.Job{
				{Name: "zebra"},
				{Name: "alpha"},
				{Name: "merge", Needs: ptr([]string{"zebra", "alpha"})},
			},
			expected: [][]string{{"alpha", "merge", "zebra"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := union(tt.jobs)
			actual := clustersToNames(result)

			if !clustersEqual(actual, tt.expected) {
				t.Errorf("union() = %v, want %v", actual, tt.expected)
			}
		})
	}
}

func TestFind(t *testing.T) {
	tests := []struct {
		name           string
		parent         map[string]models.Job
		findJob        string
		expectedRoot   string
		checkPathComp  bool
		pathCompJob    string
		pathCompExpect string
	}{
		{
			name: "simple chain with path compression",
			parent: map[string]models.Job{
				"a": {Name: "a"},
				"b": {Name: "a"},
				"c": {Name: "b"},
			},
			findJob:        "c",
			expectedRoot:   "a",
			checkPathComp:  true,
			pathCompJob:    "c",
			pathCompExpect: "a",
		},
		{
			name: "already root",
			parent: map[string]models.Job{
				"a": {Name: "a"},
			},
			findJob:      "a",
			expectedRoot: "a",
		},
		{
			name: "two level chain",
			parent: map[string]models.Job{
				"root":  {Name: "root"},
				"child": {Name: "root"},
			},
			findJob:      "child",
			expectedRoot: "root",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := find(tt.findJob, tt.parent)
			if result.Name != tt.expectedRoot {
				t.Errorf("find() = %v, want %v", result.Name, tt.expectedRoot)
			}

			if tt.checkPathComp {
				if tt.parent[tt.pathCompJob].Name != tt.pathCompExpect {
					t.Errorf("path compression failed: parent[%s] = %v, want %s",
						tt.pathCompJob, tt.parent[tt.pathCompJob].Name, tt.pathCompExpect)
				}
			}
		})
	}
}

// Helper functions

func ptr(s []string) *[]string {
	return &s
}

func clustersToNames(clusters [][]models.Job) [][]string {
	result := make([][]string, len(clusters))
	for i, cluster := range clusters {
		names := make([]string, len(cluster))
		for j, job := range cluster {
			names[j] = job.Name
		}

		sort.Strings(names)
		result[i] = names
	}

	sort.Slice(result, func(i, j int) bool {
		if len(result[i]) == 0 {
			return true
		}

		if len(result[j]) == 0 {
			return false
		}

		return result[i][0] < result[j][0]
	})

	return result
}

func clustersEqual(a, b [][]string) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if !slices.Equal(a[i], b[i]) {
			return false
		}
	}

	return true
}
