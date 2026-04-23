package git

type IGit interface {
	// Clones a git repository to a local temporary directory and returns the path
	CloneRepository(repository, branch, commit string) (string, error)
}
