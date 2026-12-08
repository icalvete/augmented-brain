package remote

import (
	"path/filepath"

	"github.com/icalvete/augmented-brain/internal/paths"
)

// TrustTarget is the folder whose answer to Claude's trust question counts for folder:
// the root of the git repository it lies in, the main repository of a git worktree
// (a bare one too), or the folder itself outside a repository. Symbolic links resolved,
// as Claude sees its folder. Accepting the question there once covers every worktree
// of the repository: Claude keeps the answer under the main repository (measured on
// 9-nov), so session start names that folder when it asks the user to trust one.
func TrustTarget(folder string) string {
	start := filepath.Clean(folder)
	if real, err := paths.Resolve(folder); err == nil {
		start = real
	}
	if real, err := filepath.EvalSymlinks(start); err == nil {
		start = real
	}
	top := repoTop(start)
	if top == "" {
		return start
	}
	if root := WorktreeRoot(top); root != "" {
		return root
	}
	return top
}
