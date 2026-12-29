package intent

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"testing"
)

func TestPublishedModel(t *testing.T) {
	b, err := os.ReadFile("release/v2/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest Manifest
	if json.Unmarshal(b, &manifest) != nil || manifest.Format != Format || manifest.SHA256 != Digest(bundledData) || manifest.Revision != BundledRevision() {
		t.Fatal("release metadata does not match model")
	}
	data, _, err := Export(manifest.Revision)
	if err != nil {
		t.Fatal(err)
	}
	m, _, err := Decode(data)
	if err != nil || len(m.params) != len(Bundled().params) {
		t.Fatal("published vocabulary differs from training")
	}
	// Exp implementations can differ by a few ulps across CPU architectures.
	for k, row := range m.params {
		want, ok := Bundled().params[k]
		if !ok {
			t.Fatal("unexpected feature", k)
		}
		for i, w := range row {
			if math.Abs(w-want[i]) > 1e-10 {
				t.Fatal("training mismatch", k)
			}
		}
	}
}

func TestOnlyPublicTrainingDataCanBeExported(t *testing.T) {
	a, _, err := Export(2)
	if err != nil {
		t.Fatal(err)
	}
	private := Bundled().WithCorrections([]Example{{"privateword", []Kind{Memory}}})
	if private == Bundled() || private.params["privateword"] == (weights{}) {
		t.Fatal("missing private adaptation")
	}
	b, _, err := Export(2)
	if err != nil || !bytes.Equal(a, b) || bytes.Contains(b, []byte("privateword")) {
		t.Fatal("public export changed")
	}
	if _, _, err := Export(0); err == nil {
		t.Fatal("zero revision")
	}
}

func TestRejectMalformedModel(t *testing.T) {
	valid := []byte(`{"format":"cove-intent-v1","revision":1,"labels":["skill","app","memory"],"weights":{"":[0,0,0],"read":[1,2,3]}}`)
	if _, _, err := Decode(valid); err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{{"v1", "v2"}, {`"app"`, `"skill"`}, {`"revision":1`, `"revision":1,"revision":1`}, {"[1,2,3]", "[1,2]"}, {"[1,2,3]", "[1,2,3,4]"}, {"[1,2,3]", "null"}, {"[1,2,3]", "[101,0,0]"}, {`""`, `"bias"`}, {"read", "Read"}, {"read", "read me"}} {
		if _, _, err := Decode(bytes.Replace(valid, []byte(pair[0]), []byte(pair[1]), 1)); err == nil {
			t.Error("accepted", pair)
		}
	}
	if _, _, err := Decode(make([]byte, MaxModelBytes+1)); err == nil {
		t.Fatal("oversized")
	}
}

// The first clients have a fixed manifest URL and also load the cache on
// startup. Preserve that channel and prevent a rollback from loading v2.
func TestReleaseChannels(t *testing.T) {
	old, err := os.ReadFile("release/model.json")
	if err != nil {
		t.Fatal(err)
	}
	meta, err := os.ReadFile("release/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest Manifest
	if json.Unmarshal(meta, &manifest) != nil || manifest.Format != "cove-intent-v1" || manifest.Revision != 1 ||
		manifest.SHA256 != "d522c3cd24bd94e0b0c7dfd1aed9b737d970351de0a38e22ea2e90887e268abc" || Digest(old) != manifest.SHA256 {
		t.Fatal("legacy channel changed")
	}
	legacy, rev, err := Decode(old)
	if err != nil || rev != 1 {
		t.Fatal("legacy installation cannot be opened", err)
	}
	if got := legacy.Rank("OCR this receipt", catalog, nil); !hasBoth(got, "ocr", "account") {
		t.Fatalf("legacy manual lookup lost the tool or app: %v", got)
	}
	if _, _, err := Export(1); err == nil {
		t.Fatal("export overwrote the legacy revision")
	}
	if _, _, err := Decode(bytes.Replace(bundledData, []byte(Format), []byte(manifest.Format), 1)); err == nil {
		t.Fatal("accepted a legacy label on multilingual weights")
	}
	if _, _, err := Decode(bytes.Replace(bundledData, []byte(Format), []byte("cove-intent-v99"), 1)); err == nil {
		t.Fatal("accepted an unknown format")
	}
}
