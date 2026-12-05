package cmd

import (
	"os"
	"testing"

	"masbench/internals/config"
)

func TestCreateSwitchList(t *testing.T) {
	dir := t.TempDir()
	if err := config.CreateBenchmark(dir, "default", []byte("a")); err != nil {
		t.Fatal(err)
	}
	config.SetActiveBenchmark(dir, "default")
	if err := config.CreateBenchmark(dir, "b", []byte("b")); err != nil {
		t.Fatal(err)
	}
	if a, _ := config.ActiveBenchmark(dir); a != "default" {
		t.Fatalf("create switched: %s", a)
	}
	if err := config.CreateBenchmark(dir, "b", []byte("changed")); err == nil {
		t.Fatal("duplicate create succeeded")
	}
	p := config.BenchmarkDir(dir, "b") + "/config.yml"
	if got, _ := os.ReadFile(p); string(got) != "b" {
		t.Fatal("duplicate create changed files")
	}
	if err := config.SwitchBenchmark(dir, "nope"); err == nil {
		t.Fatal("switch to missing succeeded")
	}
	if err := config.SwitchBenchmark(dir, "b"); err != nil {
		t.Fatal(err)
	}
	if a, _ := config.ActiveBenchmark(dir); a != "b" {
		t.Fatalf("active %s", a)
	}
	names, _ := config.ListBenchmarks(dir)
	if len(names) != 2 || names[0] != "b" || names[1] != "default" {
		t.Fatalf("names %v", names)
	}
	if err := listBenchmarks(dir); err != nil {
		t.Fatal(err)
	}
	if err := config.CreateBenchmark(dir, "../x", nil); err == nil {
		t.Fatal("bad name accepted")
	}
}
