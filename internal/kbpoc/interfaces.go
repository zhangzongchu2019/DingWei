package kbpoc

import "context"

// Snapshot always pins one locally resolved full commit; a moving ref alone is
// never an index key. Implementations must reject unknown refs and invalid IDs.
type Snapshot struct {
	RepositoryID  string // Trusted local registry identity; never a caller URL.
	Ref           string
	Commit        string
	PolicyVersion string
}

type TreeEntry struct {
	Path   string
	Mode   string
	BlobID string
	Size   int64
}

// LocalGitReader is a draft. A later implementation may only read an explicitly
// supplied, isolated local bare clone. No fetch, checkout, hooks or URL methods.
// ListTree must be bounded and CheckPath must precede ReadBlob. ReadBlob must
// independently enforce mode, blob identity/size and the positive byte limit.
type LocalGitReader interface {
	ResolveLocal(context.Context, string) (Snapshot, error)
	ListTree(context.Context, Snapshot) ([]TreeEntry, error)
	ReadBlob(context.Context, Snapshot, TreeEntry, int64) ([]byte, error)
}

// ContentGate is also required for the three allowed evidence filenames. A nil
// implementation, an error or nonempty rejection must prevent index publication.
// Metadata, anchors and authorization are NOT established by CheckPath alone.
type ContentGate interface {
	Check(context.Context, Snapshot, TreeEntry, []byte) (Rejection, error)
}

// GenerationBuilder is the future all-or-nothing boundary: fully rebuild one
// ref on any tip change; never blend commits. Failure keeps the old generation
// and marks it suspect. No implementation or caller is supplied in the kickoff.
type GenerationBuilder interface {
	RebuildLocal(context.Context, Snapshot, LocalGitReader, ContentGate) error
}
