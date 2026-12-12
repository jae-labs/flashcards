package commands

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/jae-labs/flashcards/internal/config"
	"github.com/jae-labs/flashcards/internal/ollama"
	"github.com/jae-labs/flashcards/internal/security"
	"github.com/jae-labs/flashcards/internal/store"
	"github.com/jae-labs/flashcards/internal/tui"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

type generationFinished string

type spinnerModel struct {
	spinner  spinner.Model
	generate tea.Cmd
	msg      string
	done     bool
}

func (m spinnerModel) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, m.generate)
}

func (m spinnerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if result, ok := msg.(generationFinished); ok {
		m.msg = string(result)
		m.done = true
		return m, tea.Quit
	}
	if tickMsg, ok := msg.(spinner.TickMsg); ok {
		if m.done {
			return m, tea.Quit
		}
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(tickMsg)
		return m, cmd
	}
	return m, nil
}

func (m spinnerModel) View() string {
	if m.done {
		return "" // The caller prints the final result after the spinner stops.
	}
	return fmt.Sprintf("%s Generating flashcards...", m.spinner.View())
}

var GenerateCmd = &cobra.Command{
	Use:   "generate",
	Args:  cobra.NoArgs,
	Short: "Generate flashcards from markdown files",
	Long: `Generate flashcards from markdown files using local Ollama AI models.
	
This command processes markdown files (or directories containing markdown files)
and automatically generates question-answer pairs using the configured Ollama model.
Each flashcard is stored in the local SQLite database for review.`,
	Run: func(cmd *cobra.Command, args []string) {
		path, _ := cmd.Flags().GetString("path")
		if path == "" {
			tui.PrintError("Please provide a file or folder with --path", nil)
			os.Exit(1)
		}

		// Validate the input path for security
		if err := security.ValidateFilePath(path); err != nil {
			tui.PrintError("Invalid file path:", err)
			os.Exit(1)
		}

		// Load configuration
		cfg := config.LoadConfig()
		model := cfg.OllamaModel
		if flag := cmd.Flag("model"); flag != nil && flag.Changed && flag.Value.String() != "" {
			model = flag.Value.String()
		}

		// Validate Ollama URL
		if err := security.ValidateURL(cfg.OllamaURL); err != nil {
			tui.PrintError("Invalid Ollama URL:", err)
			os.Exit(1)
		}

		tui.PrintInfo(fmt.Sprintf("Model: %s", model))
		tui.PrintInfo(fmt.Sprintf("Database: %s", cfg.DatabasePath))
		tui.PrintInfo(fmt.Sprintf("API Target: %s", cfg.OllamaURL))

		files, err := getMarkdownFiles(path)
		if err != nil {
			tui.PrintError("File error:", err)
			os.Exit(1)
		}

		if len(files) == 0 {
			tui.PrintInfo("No Markdown files found. Choose a .md or .markdown file, or a directory containing Markdown files.")
			return
		}

		for _, f := range files {
			absPath, _ := filepath.Abs(f)
			processed, err := Store.IsFileProcessed(absPath)
			if err != nil {
				tui.PrintError("DB query error:", err)
				continue
			}
			if processed {
				tui.PrintInfo(fmt.Sprintf("Skipping already processed: %s", absPath))
				continue
			}

			data, err := os.ReadFile(filepath.Clean(f))
			if err != nil {
				tui.PrintError("Read error:", err)
				continue
			}

			prompt := fmt.Sprintf(`You are an expert flashcard generator. Your task is to extract spaced repetition flashcards from the following markdown content.

Strictly output ONLY pairs in this format, with no extra text, explanations, or numbering:
Q: <question>
A: <answer>

Repeat for each flashcard. Do not include any other text, headers, or formatting. Do not add explanations, summaries, or comments. Only output Q: and A: pairs, one after another.

Example:
Q: What is the capital of France?
A: Paris
Q: What is 2+2?
A: 4

Markdown:
%s`, string(data))

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			database := Store
			sm := spinnerModel{
				spinner: spinner.New(),
				generate: func() tea.Msg {
					return generateFlashcards(ctx, database, model, cfg.OllamaURL, prompt, absPath)
				},
			}
			result, err := tea.NewProgram(sm).Run()
			cancel()
			if err != nil {
				tui.PrintError("TUI error:", err)
				continue
			}
			finished, ok := result.(spinnerModel)
			if ok && finished.done && finished.msg != "" {
				tui.PrintSuccess(finished.msg)
			}
		}
	},
}

func generateFlashcards(ctx context.Context, database *store.Store, model, url, prompt, absPath string) generationFinished {
	resp, err := ollama.GenerateQA(ctx, model, url, prompt)
	if err != nil {
		return generationFinished(fmt.Sprintf("Ollama error: %v", err))
	}
	qas, err := ollama.ParseFlashcards(resp)
	if err != nil {
		return generationFinished(fmt.Sprintf("Ollama parsing error: %v", err))
	}

	count := 0
	for _, qa := range qas {
		fc := store.Flashcard{
			File:      absPath,
			Question:  qa["question"],
			Answer:    qa["answer"],
			RevisitIn: 0,
		}
		if err := database.InsertFlashcard(fc); err != nil {
			tui.PrintError("DB insert error:", err)
		} else {
			count++
		}
	}
	if count > 0 {
		return generationFinished(fmt.Sprintf("Processed: %s (%d flashcards generated)", absPath, count))
	}
	return generationFinished(fmt.Sprintf("No flashcards inserted for: %s", absPath))
}

func init() {
	GenerateCmd.Flags().StringP("path", "p", "", "Markdown file or folder to process")
}

func getMarkdownFiles(path string) ([]string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		// Pre-allocate slice with reasonable initial capacity to reduce allocations
		files := make([]string, 0, 10)
		err = filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && (filepath.Ext(p) == ".md" || filepath.Ext(p) == ".markdown") {
				files = append(files, p)
			}
			return nil
		})
		return files, err
	} else if filepath.Ext(path) == ".md" || filepath.Ext(path) == ".markdown" {
		return []string{path}, nil
	}
	return nil, nil
}
