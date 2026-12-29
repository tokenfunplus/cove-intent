package intent

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"slices"
	"strings"
)

// Format binds the weights to a compatible router as well as the feature
// and label layout. A v1 client cannot safely use multilingual weights.
const Format = "cove-intent-v2"
const FirstRevision uint32 = 2
const MaxModelBytes = 2 << 20

type artifact struct {
	Format   string             `json:"format"`
	Revision uint32             `json:"revision"`
	Labels   []Kind             `json:"labels"`
	Params   map[string]weights `json:"weights"`
}

type Manifest struct {
	Format   string `json:"format"`
	Revision uint32 `json:"revision"`
	SHA256   string `json:"sha256"`
}

func Digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// Decode accepts only the canonical data-only format produced by the trainer.
// Re-encoding also rejects repeated keys, null weights and extra array columns.
func Decode(data []byte) (*Model, uint32, error) {
	invalid := errors.New("invalid or incompatible Cove Intent model")
	var a artifact
	if len(data) > MaxModelBytes || json.Unmarshal(data, &a) != nil {
		return nil, 0, invalid
	}
	// Keep the original installed model usable offline until an explicit
	// update. Never let a mislabeled legacy file pass as a newer revision.
	legacy := a.Format == "cove-intent-v1" && a.Revision == 1
	if !legacy && (a.Format != Format || a.Revision < FirstRevision) {
		return nil, 0, invalid
	}
	if !slices.Equal(a.Labels, kinds[:]) || len(a.Params) < 2 || len(a.Params) > 32768 {
		return nil, 0, invalid
	}
	if _, ok := a.Params[""]; !ok {
		return nil, 0, invalid
	}
	for key, row := range a.Params {
		if len(key) > 256 || normalize(key) != key || strings.Contains(key, " ") {
			return nil, 0, invalid
		}
		for _, w := range row {
			if math.Abs(w) > 100 {
				return nil, 0, invalid
			}
		}
	}
	canonical, err := json.Marshal(a)
	if err != nil || !bytes.Equal(canonical, data) {
		return nil, 0, invalid
	}
	return &Model{params: a.Params, legacy: legacy}, a.Revision, nil
}
