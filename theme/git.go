package theme

import "image/color"

// GitColors gives Git-specific meanings to badges, summary counts and diff signs.
// Unset fields inherit the component's ordinary text or semantic status color.
type GitColors struct {
	Staged, Modified, Deleted, Renamed, TypeChanged, Untracked, Conflicted color.Color
	Branch, Ahead, Behind, Stashed                                         color.Color
	SummaryBranch, ChangedFiles, UntrackedFiles, AddedLines, RemovedLines  color.Color
	DiffAdd, DiffDelete                                                    color.Color
}

func darkGitColors(p PaletteConfig) GitColors {
	return GitColors{
		Staged:         p.override(roleGitFileStaged, roleStatusSuccess),
		Modified:       p.override(roleGitFileModified, roleStatusWarning),
		Deleted:        p.override(roleGitFileDeleted, roleStatusError),
		Renamed:        p.override(roleGitFileRenamed, roleStatusWarning),
		TypeChanged:    p.override(roleGitFileTypechanged, roleStatusWarning),
		Untracked:      p.override(roleGitFileUntracked, roleStatusInfo),
		Conflicted:     p.override(roleGitFileConflicted, roleStatusError),
		Branch:         p.override(roleGitFileBranch, roleStatusInfo),
		Ahead:          p.override(roleGitFileAhead, roleText),
		Behind:         p.override(roleGitFileBehind, roleText),
		Stashed:        p.override(roleGitFileStashed, roleHeading),
		SummaryBranch:  p.override(roleGitSummaryBranch, roleTextMuted),
		ChangedFiles:   p.override(roleGitSummaryChangedFiles, roleText),
		UntrackedFiles: p.role(roleGitSummaryUntrackedFiles),
		AddedLines:     p.override(roleGitSummaryAddedLines, roleStatusSuccess),
		RemovedLines:   p.override(roleGitSummaryRemovedLines, roleStatusError),
		DiffAdd:        p.override(roleDiffAdd, roleStatusSuccess),
		DiffDelete:     p.override(roleDiffDelete, roleStatusError),
	}
}
