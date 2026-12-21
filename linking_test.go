package intent

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A host that installs weights on demand must not ship the reference model.
func TestDecodeOnlyBinaryOmitsWeights(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "main.go")
	bin := filepath.Join(dir, "client")
	const client = `package main
import (
 "os"
 intent "github.com/tokenfunplus/cove-intent"
)
func main() {
 data, _ := os.ReadFile(os.Args[1])
 if _, _, err := intent.Decode(data); err != nil { os.Exit(1) }
}
`
	if err := os.WriteFile(src, []byte(client), 0600); err != nil {
		t.Fatal(err)
	}
	if output, err := exec.Command("go", "build", "-o", bin, src).CombinedOutput(); err != nil {
		t.Fatalf("build client: %v: %s", err, output)
	}
	binary, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(binary, bundledData) {
		t.Fatal("Decode linked the reference weights")
	}
}
