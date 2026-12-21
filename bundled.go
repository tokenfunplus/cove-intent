package intent

import (
	_ "embed"
	"sync"
)

//go:embed release/model.json
var bundledData []byte

var loadBundled = sync.OnceValues(func() (*Model, uint32) {
	model, revision, err := Decode(bundledData)
	if err != nil {
		panic("invalid compiled Cove Intent release")
	}
	return model, revision
})

// Bundled loads the package's immutable offline model once, with no training.
func Bundled() *Model         { model, _ := loadBundled(); return model }
func BundledRevision() uint32 { _, revision := loadBundled(); return revision }
