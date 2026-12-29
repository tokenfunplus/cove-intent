package intent

import (
	_ "embed"
	"sync"
)

//go:embed release/v2/model.json
var bundledData []byte

// Keep all references to bundledData behind explicit calls. Initializing a
// package-level closure would force Go to link the weights even in clients
// that only use Decode for user-installed models.
var (
	bundledOnce     sync.Once
	bundledModel    *Model
	bundledRevision uint32
)

func loadBundled() {
	var err error
	bundledModel, bundledRevision, err = Decode(bundledData)
	if err != nil {
		panic("invalid compiled Cove Intent release")
	}
}

// Bundled explicitly opts a client into shipping the reference weights.
func Bundled() *Model {
	bundledOnce.Do(loadBundled)
	return bundledModel
}

// BundledRevision returns the revision of the embedded reference weights.
func BundledRevision() uint32 {
	bundledOnce.Do(loadBundled)
	return bundledRevision
}
