package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPublicIndexDescribesTheClusterWithoutJavaScript(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "local"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "local", "dxregia-node.json"), []byte(`{"node":"IU3WJQ-7","port":8000,"advertisedHost":"cluster.iu3wjq.com"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	path := spotArchivePaths(root, time.Now())[0]
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	line := fmt.Sprintf("14074.0^K1ABC^%d^FT8 <b>test</b>^IU3WJQ^291^0^0^0^0^0\n", time.Now().Unix())
	if err := os.WriteFile(path, []byte(line), 0o644); err != nil {
		t.Fatal(err)
	}
	page := []byte(`<head><title>DXRegia · Stato del nodo</title></head><body><div id="app"></div></body>`)
	out := string(publicIndex(page, root))
	for _, want := range []string{"<title>DX Cluster IU3WJQ-7", `name="description"`, "cluster.iu3wjq.com:8000", "K1ABC", "14074.0", "FT8 &lt;b&gt;test&lt;/b&gt;", `<section id="cluster-info" hidden>`} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in %s", want, out)
		}
	}
	if string(publicIndex(page, t.TempDir())) != string(page) {
		t.Fatal("a node without configuration must leave the page unchanged")
	}
}
