//go:build integration

// Package integration runs the real masbench binary with the real server and
// the finalboss client.
//
// finalboss is private and this repo and its CI logs are public. Print only
// result.Output and the parsed results in failure messages, never the log files
// of a run: they contain everything the client printed.
package integration

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
	"masbench/internals/models"

	// Makes this package depend on all of masbench, so that go test does not
	// report a cached result after a change to masbench.
	_ "masbench/cmd"
)

const (
	buildLimit    = 5 * time.Minute
	masbenchLimit = time.Minute
	// maxOutput is how much output of a command is kept, in bytes.
	maxOutput = 256 * 1024
)

// finalbossCommit is the commit the client, server and levels are taken from.
//
//go:embed finalboss_commit.txt
var finalbossCommit string

// Set up once by TestMain.
var (
	masbenchBin  string
	clientBin    string
	finalbossDir string          // files of the pinned commit, not the checkout of the user
	suite        context.Context // done when the suite is interrupted
)

func TestMain(m *testing.M) {
	os.Exit(runSuite(m))
}

func runSuite(m *testing.M) int {
	var stop context.CancelFunc
	suite, stop = signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	tmp, err := os.MkdirTemp("", "masbench-integration-")
	if err == nil {
		defer os.RemoveAll(tmp)
		err = setup(tmp)
	}
	if suite.Err() != nil {
		err = errors.New("interrupted")
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot run the integration tests: %v\n", err)
		return 1
	}
	return m.Run()
}

// setup checks the requirements, then extracts finalboss and builds both
// binaries into tmp.
func setup(tmp string) error {
	finalbossCommit = strings.TrimSpace(finalbossCommit)
	masbenchBin = filepath.Join(tmp, "masbench")
	clientBin = filepath.Join(tmp, "client")
	finalbossDir = filepath.Join(tmp, "finalboss")

	gitDir, err := findFinalboss()
	if err != nil {
		return err
	}
	if err := checkJava(); err != nil {
		return err
	}

	if err := os.Mkdir(finalbossDir, 0755); err != nil {
		return err
	}
	archive := filepath.Join(tmp, "finalboss.tar")
	if out, err := tool("", nil, "git", "--git-dir", gitDir, "archive", "--format=tar", "-o", archive, finalbossCommit); err != nil {
		return fmt.Errorf("reading finalboss at commit %s: %v\n%s", finalbossCommit, err, out)
	}
	if out, err := tool(finalbossDir, nil, "tar", "-xf", archive); err != nil {
		return fmt.Errorf("extracting finalboss: %v\n%s", err, out)
	}

	if out, err := tool("", nil, "go", "build", "-buildvcs=false", "-o", masbenchBin, "masbench"); err != nil {
		return fmt.Errorf("building masbench: %v\n%s", err, out)
	}
	// Everything the compiler writes stays in tmp, because the shared build
	// cache may be saved by CI. Its messages are dropped because they quote
	// the source.
	env := []string{"GOCACHE=" + filepath.Join(tmp, "gocache"), "GOTMPDIR=" + tmp, "GOFLAGS=", "GOWORK=off"}
	if _, err := tool(finalbossDir, env, "go", "build", "-trimpath", "-buildvcs=false", "-o", clientBin, "."); err != nil {
		return fmt.Errorf("building the finalboss client: %v\n"+
			"The compiler output is hidden because finalboss is private. To see it, run 'go build .' in finalboss at commit %s", err, finalbossCommit)
	}
	return nil
}

// findFinalboss returns the git folder of FINALBOSS_DIR after checking that it
// has the pinned commit.
func findFinalboss() (string, error) {
	dir := os.Getenv("FINALBOSS_DIR")
	if dir == "" {
		return "", errors.New("FINALBOSS_DIR is not set, set it to the absolute path of a git checkout of finalboss")
	}
	if !filepath.IsAbs(dir) {
		return "", fmt.Errorf("FINALBOSS_DIR must be an absolute path, got %q", dir)
	}
	out, err := tool("", nil, "git", "-C", dir, "rev-parse", "--absolute-git-dir")
	if err != nil {
		return "", fmt.Errorf("FINALBOSS_DIR (%s) is not a usable git checkout of finalboss: %v\n%s", dir, err, out)
	}
	gitDir := strings.TrimSpace(out)
	if out, err := tool("", nil, "git", "--git-dir", gitDir, "cat-file", "-e", finalbossCommit+"^{commit}"); err != nil {
		return "", fmt.Errorf("FINALBOSS_DIR (%s) does not have the pinned commit %s: %v\n%s"+
			"Check that it is a checkout of finalboss, then run: git -C %s fetch origin %s", dir, finalbossCommit, err, out, dir, finalbossCommit)
	}
	return gitDir, nil
}

func checkJava() error {
	const need = "the server needs Java 17 or newer on the PATH"
	out, err := tool("", nil, "java", "-version")
	if err != nil {
		return fmt.Errorf("%s: %v\n%s", need, err, out)
	}
	if v := regexp.MustCompile(`version "(\d+)`).FindStringSubmatch(out); v != nil {
		if major, _ := strconv.Atoi(v[1]); major < 17 {
			return fmt.Errorf("%s, found:\n%s", need, out)
		}
	}
	return nil
}

// tool runs a command needed by the setup and returns its output.
func tool(dir string, env []string, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(suite, buildLimit)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	res, err := execute(cmd)
	return res.Output, err
}

// result is the outcome of a command.
type result struct {
	ExitCode int
	// Output is stdout and stderr together. For masbench it is safe to print:
	// what the client printed is left out.
	Output string
	// TimedOut means the command was killed because it reached its time limit.
	TimedOut bool
	// LeftRunning means the command ended but processes it started did not.
	// They have been killed.
	LeftRunning bool
}

// execute runs cmd, which must come from exec.CommandContext, in its own
// process group and kills the whole group when the context is done. No process
// of the group is left running when it returns.
func execute(cmd *exec.Cmd) (result, error) {
	var res result
	var out cappedBuffer
	cmd.Stdout, cmd.Stderr = &out, &out
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		res.TimedOut = true
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
	cmd.WaitDelay = 5 * time.Second

	err := cmd.Run()
	if cmd.Process == nil {
		return res, err // not started
	}
	if !groupEnds(cmd.Process.Pid) {
		res.LeftRunning = true
		syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		groupEnds(cmd.Process.Pid)
	}
	res.ExitCode = cmd.ProcessState.ExitCode()
	res.Output = out.String()
	return res, err
}

// groupEnds waits a short time for a process group to end.
func groupEnds(pgid int) bool {
	for i := 0; i < 100; i++ {
		if errors.Is(syscall.Kill(-pgid, 0), syscall.ESRCH) {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return false
}

// cappedBuffer keeps the first maxOutput bytes and drops the rest.
type cappedBuffer struct {
	buf       bytes.Buffer
	truncated bool
}

func (c *cappedBuffer) Write(p []byte) (int, error) {
	n := min(len(p), maxOutput-c.buf.Len())
	c.buf.Write(p[:n])
	c.truncated = c.truncated || n < len(p)
	return len(p), nil
}

func (c *cappedBuffer) String() string {
	if c.truncated {
		return c.buf.String() + "\n[output truncated]\n"
	}
	return c.buf.String()
}

// knownLine matches the lines that are safe to print while the client may be
// running. It must match a whole line: the server and the client write to the
// same output, so client text can end up inside a line of the server.
var knownLine = regexp.MustCompile(`^(` + strings.Join([]string{
	`Running benchmark: [\w.-]+`,
	`\[server\]\[info\] Running client on level file: \.massbench/[\w-]+/[\w-]+\.lvl`,
	`\[server\]\[info\] Level solved: (Yes|No)\.`,
	`\[server\]\[info\] Actions used: [\d,]+\.`,
	`\[server\]\[info\] Time to solve: [\d,.]+ seconds\.`,
	`\[server\]\[error\] The argument after -c can not be blank\.`,
	`\[server\]\[error\] Could not load domain, failed to parse level file\.`,
	`\[server\]\[error\] Could not start client process\.`,
	`\[server\]\[error\] Cannot run program "[\w./-]+": error=2, No such file or directory`,
	`\[client\]\[info\] Waiting for client process to terminate by itself\.`,
	`\[client\]\[info\] Client terminated\.`,
	`\[client\]\[info\] Client timed out\.`,
	`\[client\]\[info\] Sending termination signal to client process \(PID = \d+\)\.`,
	`\[client\]\[error\] Client closed its output stream before sending its name\.`,
	`\[client\]\[error\] Timed out while waiting for client name\.`,
	`\[client\]\[error\] Could not send level to client and/or log\.`,
	`\[client\]\[error\] Stream closed`,
	`\[output truncated\]`,
}, "|") + `)?\n?$`)

// serverEnded matches what masbench prints once the server and the client have
// ended.
var serverEnded = regexp.MustCompile(`^\x1b\[(32mBenchmark run completed successfully\.|31mError running benchmark: .*)\x1b\[0m\n$`)

// hideClientOutput removes what the client printed from the output of masbench,
// such as stack traces with source paths. Unknown lines are hidden too, until
// masbench reports that the server has ended.
func hideClientOutput(out string) string {
	if !strings.Contains(out, "[server]") {
		return out // the server prints a line before it starts the client
	}
	var kept strings.Builder
	ended, hidden := false, 0
	for _, line := range strings.SplitAfter(out, "\n") {
		ended = ended || serverEnded.MatchString(line)
		if ended || knownLine.MatchString(line) {
			kept.WriteString(line)
		} else {
			hidden++
		}
	}
	if hidden > 0 {
		fmt.Fprintf(&kept, "[%d lines hidden, they may come from the client]\n", hidden)
	}
	return kept.String()
}

// project is a temporary folder in which masbench is used.
type project struct {
	t      *testing.T
	dir    string
	config models.Config
}

// newProject creates a project with one active benchmark, "default", that has
// no levels yet. To use other settings, change config and call saveConfig.
func newProject(t *testing.T) *project {
	t.Helper()
	p := &project{t: t, dir: t.TempDir(), config: models.Config{
		ServerPath:          filepath.Join(finalbossDir, "server.jar"),
		LevelsDir:           filepath.Join(finalbossDir, "levels"),
		BenchmarkFolder:     "benchmarks",
		ClientCommand:       clientBin,
		Timeout:             10,
		AlgorithmFlagFormat: "-%s",
	}}
	// Written directly, because masbench init asks questions.
	if err := os.MkdirAll(p.path(".massbench", "default"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.path(".massbench", "active"), []byte("default\n"), 0644); err != nil {
		t.Fatal(err)
	}
	p.saveConfig()
	return p
}

// path returns the absolute path of a file in the project.
func (p *project) path(elem ...string) string {
	return filepath.Join(append([]string{p.dir}, elem...)...)
}

// saveConfig writes config to the default benchmark.
func (p *project) saveConfig() {
	p.t.Helper()
	data, err := yaml.Marshal(&p.config)
	if err != nil {
		p.t.Fatal(err)
	}
	if err := os.WriteFile(p.path(".massbench", "default", "config.yml"), data, 0644); err != nil {
		p.t.Fatal(err)
	}
}

// masbench runs masbench in the project with an empty stdin. The test fails if
// masbench does not finish or leaves processes running, but not if the exit
// code is an error.
func (p *project) masbench(args ...string) result {
	p.t.Helper()
	res := p.masbenchWithin(masbenchLimit, args...)
	if res.TimedOut {
		p.t.Fatalf("masbench %v did not finish within %v\n%s", args, masbenchLimit, res.Output)
	}
	if res.LeftRunning {
		p.t.Fatalf("masbench %v left processes running\n%s", args, res.Output)
	}
	return res
}

// masbenchWithin is like masbench, but with another time limit and without
// failing the test: check TimedOut and LeftRunning in the result.
func (p *project) masbenchWithin(limit time.Duration, args ...string) result {
	p.t.Helper()
	ctx, cancel := context.WithTimeout(suite, limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, masbenchBin, args...)
	cmd.Dir = p.dir
	res, err := execute(cmd)
	if suite.Err() != nil {
		p.t.Fatal("the suite was interrupted")
	}
	var exit *exec.ExitError
	if err != nil && !res.TimedOut && !res.LeftRunning && !errors.As(err, &exit) {
		p.t.Fatalf("masbench %v: %v", args, err)
	}
	res.Output = hideClientOutput(res.Output)
	return res
}

// addLevels adds levels of finalboss, such as "SAsimple1", to the active
// benchmark.
func (p *project) addLevels(names ...string) {
	p.t.Helper()
	args := []string{"add"}
	for _, n := range names {
		args = append(args, filepath.Join(finalbossDir, "levels", n+".lvl"))
	}
	if res := p.masbench(args...); res.ExitCode != 0 {
		p.t.Fatalf("masbench add: exit code %d\n%s", res.ExitCode, res.Output)
	}
}

// results reads the CSV of a run. The rows are keyed by level name, and the
// values of a row by column name, such as models.ColActions.
func (p *project) results(run string) map[string]map[string]string {
	p.t.Helper()
	f, err := os.Open(p.path(p.config.BenchmarkFolder, run, run+"_results.csv"))
	if err != nil {
		p.t.Fatal(err)
	}
	defer f.Close()
	records, err := csv.NewReader(f).ReadAll()
	if err != nil || len(records) == 0 {
		p.t.Fatalf("the CSV of %s cannot be read or has no header: %v", run, err)
	}
	rows := map[string]map[string]string{}
	for _, record := range records[1:] {
		row := map[string]string{}
		for i, column := range records[0] {
			row[column] = record[i]
		}
		name := row[models.ColLevelName]
		if rows[name] != nil {
			p.t.Fatalf("level %q is in the CSV of %s more than once", name, run)
		}
		rows[name] = row
	}
	return rows
}

// knownFailure marks a check that fails because of an open issue. While the bug
// is there the test is skipped with the issue number. Once it is gone the test
// fails, so the fix has to turn it into a normal check. It ends the test, so it
// must come last. The bug must show every time, or the test becomes flaky.
//
//	knownFailure(t, 47, res.TimedOut, "init never stops when its input ends")
func knownFailure(t *testing.T, issue int, bugIsThere bool, symptom string) {
	t.Helper()
	if bugIsThere {
		t.Skipf("known failure #%d: %s", issue, symptom)
	}
	t.Fatalf("#%d seems fixed (it was: %s): replace knownFailure with a normal check", issue, symptom)
}
