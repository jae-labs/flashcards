package commands

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	testAdminCommand    = "admin"
	testReviewCommand   = "review"
	testGenerateCommand = "generate"
	testArgSeparator    = "--"
	testPathFlag        = "--path"
	testTidesQuestion   = "What causes tides?"
	testScienceDeck     = "science.md"
	testTidesAnswer     = "Gravitational pull."
)

const runExitTest = "FLASHCARDS_TEST_RUN_CLI"

func TestCLIExitStatus(t *testing.T) {
	if os.Getenv(runExitTest) == "1" {
		http.DefaultTransport = syntheticGenerationTransport(func(*http.Request) (*http.Response, error) {
			t.Error("argument validation and empty input must not contact a model")
			return nil, errors.New("unexpected model request")
		})
		for i, arg := range os.Args {
			if arg == testArgSeparator {
				RootCmd.SetArgs(os.Args[i+1:])
				Execute()
				return
			}
		}
		t.Fatal("missing subprocess argument separator")
	}

	workDir := t.TempDir()
	dataDir := filepath.Join(workDir, "data")
	blocker := filepath.Join(workDir, "not-a-directory")
	if err := os.WriteFile(blocker, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dataDir, "flashcards.db"), 0700); err != nil {
		t.Fatal(err)
	}
	validDataDir := filepath.Join(workDir, "valid")
	noMarkdownDir := filepath.Join(workDir, "no-markdown")
	if err := os.Mkdir(noMarkdownDir, 0700); err != nil {
		t.Fatal(err)
	}
	plainText := filepath.Join(noMarkdownDir, "draft.txt")
	if err := os.WriteFile(plainText, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	const noMarkdownMessage = "No Markdown files found. Choose a .md or .markdown file"
	const unexpectedArg = "extra"

	unreadableArchive := filepath.Join(workDir, "notes", "archive")
	if err := os.MkdirAll(unreadableArchive, 0700); err != nil {
		t.Fatal(err)
	}
	withholdPermission(t, unreadableArchive)

	type cliCase struct {
		name, dataDir, url, want string
		args                     []string
		additionalDiagnostic     string
		wantSuccess              bool
		wantNoData               bool
		checkStreams             bool
	}
	tests := []cliCase{
		{name: "unknown command", dataDir: filepath.Join(workDir, "unknown"), args: []string{"unknown-command"}, want: `unknown command "unknown-command"`, wantNoData: true, checkStreams: true},
		{
			name: "generation rejects extra positional arguments", dataDir: filepath.Join(workDir, "extra-generate"),
			args: []string{testGenerateCommand, testPathFlag, plainText, unexpectedArg},
			want: `unknown command "extra" for "flashcards generate"`, wantNoData: true,
		},
		{
			name: "review rejects extra positional arguments", dataDir: filepath.Join(workDir, "extra-review"),
			args: []string{testReviewCommand, unexpectedArg},
			want: `unknown command "extra" for "flashcards review"`, wantNoData: true,
		},
		{
			name: "admin rejects extra positional arguments", dataDir: filepath.Join(workDir, "extra-admin"),
			args: []string{testAdminCommand, unexpectedArg},
			want: `unknown command "extra" for "flashcards admin"`, wantNoData: true,
		},
		{
			name: "generation help remains local", dataDir: filepath.Join(workDir, "local-help"),
			args: []string{testGenerateCommand, "--help"}, want: testPathFlag,
			additionalDiagnostic: "--model", wantSuccess: true, wantNoData: true, checkStreams: true,
		},
		{name: "data directory blocked", dataDir: blocker, args: []string{testReviewCommand}, want: "Could not create data directory"},
		{name: "database path is a directory", dataDir: dataDir, args: []string{testReviewCommand}, want: "Database initialization failed"},
		{name: "missing generation path", dataDir: validDataDir, args: []string{testGenerateCommand}, want: "Please provide a file or folder"},
		{name: "generation path does not exist", dataDir: validDataDir, args: []string{testGenerateCommand, testPathFlag, filepath.Join(workDir, "absent.md")}, want: "Invalid file path"},
		{name: "invalid Ollama target", dataDir: validDataDir, args: []string{testGenerateCommand, testPathFlag, workDir}, url: "http://%", want: "Invalid Ollama URL"},
		{name: "directory has no Markdown files", dataDir: validDataDir, args: []string{testGenerateCommand, testPathFlag, noMarkdownDir}, want: noMarkdownMessage, wantSuccess: true},
		{name: "explicit file is not Markdown", dataDir: validDataDir, args: []string{testGenerateCommand, testPathFlag, plainText}, want: noMarkdownMessage, wantSuccess: true},
	}
	if _, err := os.ReadDir(unreadableArchive); errors.Is(err, fs.ErrPermission) {
		tests = append(tests, cliCase{
			name: "generation directory includes an unreadable archive", dataDir: validDataDir,
			args: []string{testGenerateCommand, testPathFlag, filepath.Dir(unreadableArchive)},
			url:  "http://localhost:11434/api/generate", want: "File error:", additionalDiagnostic: "archive",
		})
	} else {
		t.Run("generation directory includes an unreadable archive", func(t *testing.T) {
			t.Skipf("fixture permissions are not enforced: %v", err)
		})
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			args := append([]string{"-test.run=^TestCLIExitStatus$", testArgSeparator}, tc.args...)
			executable, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			cli := exec.CommandContext(ctx, executable, args...)
			cli.Env = append(os.Environ(), runExitTest+"=1", "FLASHCARDS_DATA_DIR="+tc.dataDir, "FLASHCARDS_OLLAMA_URL="+tc.url)
			var stdout, stderr bytes.Buffer
			cli.Stdout, cli.Stderr = &stdout, &stderr
			err = cli.Run()
			output := stdout.String() + stderr.String()
			if tc.wantNoData {
				if _, statErr := os.Stat(tc.dataDir); !errors.Is(statErr, fs.ErrNotExist) {
					t.Errorf("argument handling unexpectedly initialized data: stat error = %v", statErr)
				}
			}
			if tc.wantSuccess {
				if err != nil {
					t.Fatalf("got process error %v and output %q; want exit 0", err, output)
				}
			} else {
				var exitErr *exec.ExitError
				if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
					t.Fatalf("got process error %v and output %q; want exit 1", err, output)
				}
			}
			for _, diagnostic := range []string{tc.want, tc.additionalDiagnostic} {
				if !strings.Contains(output, diagnostic) {
					t.Errorf("output %q does not contain %q", output, diagnostic)
				}
			}
			if tc.checkStreams {
				if tc.wantSuccess {
					if !strings.Contains(stdout.String(), tc.want) || stderr.Len() != 0 {
						t.Errorf("help should go to stdout only; stdout=%q stderr=%q", stdout.String(), stderr.String())
					}
				} else if stdout.Len() != 0 || strings.Count(stderr.String(), tc.want) != 1 {
					t.Errorf("expected one diagnostic on stderr and no stdout; stdout=%q stderr=%q", stdout.String(), stderr.String())
				}
			}
		})
	}
}

func TestGenerateSkipsFileWhenDatabaseCannotBeRead(t *testing.T) {
	database := useTestStore(t)
	database.Close()
	notePath := filepath.Join(t.TempDir(), "notes.md")
	if err := os.WriteFile(notePath, []byte("# Synthetic notes"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FLASHCARDS_OLLAMA_URL", "")
	flags := GenerateCmd.Flags()
	oldPath, err := flags.GetString("path")
	if err != nil {
		t.Fatal(err)
	}
	oldChanged := flags.Changed("path")
	t.Cleanup(func() {
		if err := flags.Set("path", oldPath); err != nil {
			t.Error(err)
		}
		flags.Lookup("path").Changed = oldChanged
	})
	if err := flags.Set("path", notePath); err != nil {
		t.Fatal(err)
	}
	output := captureCommandOutput(t, func() { GenerateCmd.Run(GenerateCmd, nil) })
	if !strings.Contains(output, "DB query error") {
		t.Errorf("output %q did not identify a database query error", output)
	}
}
