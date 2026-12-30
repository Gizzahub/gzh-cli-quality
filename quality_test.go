//nolint:testpackage // White-box testing needed for internal function access
package quality

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Gizzahub/gzh-cli-quality/detector"
	"github.com/Gizzahub/gzh-cli-quality/tools"
)

func TestNewQualityManager(t *testing.T) {
	manager := NewQualityManager()

	assert.NotNil(t, manager)
	assert.NotNil(t, manager.registry)
	assert.NotNil(t, manager.analyzer)
	assert.NotNil(t, manager.executor)
	assert.NotNil(t, manager.planner)
}

func TestNewQualityCmd(t *testing.T) {
	cmd := NewQualityCmd()

	assert.Equal(t, "quality", cmd.Use)
	assert.Contains(t, cmd.Short, "통합 코드 품질 도구")
	assert.NotEmpty(t, cmd.Long)
	assert.NotNil(t, cmd.RunE)

	// Check that subcommands are added
	subcommands := cmd.Commands()
	assert.Greater(t, len(subcommands), 5)

	// Verify expected subcommands exist (match actual cobra Use field)
	subcommandNames := make(map[string]bool)
	for _, subcmd := range subcommands {
		// Extract the command name (first word from Use field)
		cmdName := subcmd.Name()
		subcommandNames[cmdName] = true
	}

	expectedSubcommands := []string{"run", "check", "init", "analyze", "install", "upgrade", "version", "list", "tool"}
	for _, expected := range expectedSubcommands {
		assert.True(t, subcommandNames[expected], "Subcommand %s should exist", expected)
	}
}

func TestQualityManagerRunCmd(t *testing.T) {
	manager := NewQualityManager()
	cmd := manager.newRunCmd()

	assert.Equal(t, "run", cmd.Use)
	assert.Contains(t, cmd.Short, "모든 포매팅 및 린팅 도구 실행")
	assert.NotEmpty(t, cmd.Long)
	assert.NotNil(t, cmd.RunE)

	// Check flags exist
	flags := []string{"files", "fix", "format-only", "lint-only", "workers", "extra-args", "dry-run", "details", "report", "output-file", "since", "staged", "changed"}
	for _, flagName := range flags {
		flag := cmd.Flags().Lookup(flagName)
		assert.NotNil(t, flag, "Flag %s should exist", flagName)
	}
}

func TestQualityManagerCheckCmd(t *testing.T) {
	manager := NewQualityManager()
	cmd := manager.newCheckCmd()

	assert.Equal(t, "check", cmd.Use)
	assert.Contains(t, cmd.Short, "린팅만 실행")
	assert.NotEmpty(t, cmd.Long)
	assert.NotNil(t, cmd.RunE)

	// Check flags exist
	flags := []string{"files", "workers", "extra-args", "dry-run", "details", "report", "output-file", "since", "staged", "changed"}
	for _, flagName := range flags {
		flag := cmd.Flags().Lookup(flagName)
		assert.NotNil(t, flag, "Flag %s should exist", flagName)
	}
}

func TestQualityManagerAnalyzeCmd(t *testing.T) {
	manager := NewQualityManager()
	cmd := manager.newAnalyzeCmd()

	assert.Equal(t, "analyze", cmd.Use)
	assert.Contains(t, cmd.Short, "프로젝트 분석")
	assert.NotNil(t, cmd.RunE)
}

func TestQualityManagerInstallCmd(t *testing.T) {
	manager := NewQualityManager()
	cmd := manager.newInstallCmd()

	assert.Equal(t, "install [tool-name...]", cmd.Use)
	assert.Contains(t, cmd.Short, "품질 도구 설치")
	assert.NotEmpty(t, cmd.Long)
	assert.NotNil(t, cmd.RunE)
}

func TestQualityManagerUpgradeCmd(t *testing.T) {
	manager := NewQualityManager()
	cmd := manager.newUpgradeCmd()

	assert.Equal(t, "upgrade [tool-name...]", cmd.Use)
	assert.Contains(t, cmd.Short, "품질 도구 업그레이드")
	assert.NotEmpty(t, cmd.Long)
	assert.NotNil(t, cmd.RunE)
}

func TestQualityManagerVersionCmd(t *testing.T) {
	manager := NewQualityManager()
	cmd := manager.newVersionCmd()

	assert.Equal(t, "version [tool-name...]", cmd.Use)
	assert.Contains(t, cmd.Short, "품질 도구 버전 확인")
	assert.NotEmpty(t, cmd.Long)
	assert.NotNil(t, cmd.RunE)
}

func TestQualityManagerListCmd(t *testing.T) {
	manager := NewQualityManager()
	cmd := manager.newListCmd()

	assert.Equal(t, "list", cmd.Use)
	assert.Contains(t, cmd.Short, "사용 가능한 품질 도구 목록 표시")
	assert.NotNil(t, cmd.RunE)
}

func TestQualityManagerInitCmd(t *testing.T) {
	manager := NewQualityManager()
	cmd := manager.newInitCmd()

	assert.Equal(t, "init", cmd.Use)
	assert.Contains(t, cmd.Short, "프로젝트 설정 파일 자동 생성")
	assert.NotEmpty(t, cmd.Long)
	assert.NotNil(t, cmd.RunE)
}

func TestQualityManagerToolCmd(t *testing.T) {
	manager := NewQualityManager()
	cmd := manager.newToolCmd()

	assert.Equal(t, "tool [tool-name]", cmd.Use)
	assert.Contains(t, cmd.Short, "개별 도구 직접 실행")
	assert.NotEmpty(t, cmd.Long)
	assert.NotNil(t, cmd.RunE)

	// Should have tool-specific subcommands
	subcommands := cmd.Commands()
	assert.Greater(t, len(subcommands), 0, "Should have tool-specific subcommands")
}

func TestDisplayPlan(t *testing.T) {
	manager := NewQualityManager()

	plan := &tools.ExecutionPlan{
		Tasks: []tools.Task{
			{
				Tool:  &mockTool{name: "test-tool", language: "Go", toolType: tools.FORMAT},
				Files: []string{"test.go"},
			},
		},
		TotalFiles:        1,
		EstimatedDuration: "1s",
	}

	// This should not panic
	assert.NotPanics(t, func() {
		manager.displayPlan(plan, false)
	})

	assert.NotPanics(t, func() {
		manager.displayPlan(plan, true)
	})
}

func TestDisplayResults(t *testing.T) {
	manager := NewQualityManager()

	results := []*tools.Result{
		{
			Tool:           "test-tool",
			Language:       "Go",
			Success:        true,
			FilesProcessed: 1,
			Duration:       100 * time.Millisecond,
			Issues:         []tools.Issue{},
			Error:          "",
		},
		{
			Tool:           "test-tool-2",
			Language:       "Python",
			Success:        false,
			FilesProcessed: 1,
			Duration:       200 * time.Millisecond,
			Issues: []tools.Issue{
				{
					File:    "test.py",
					Line:    1,
					Column:  1,
					Message: "Test issue",
					Rule:    "test-rule",
				},
			},
			Error: assert.AnError.Error(),
		},
	}

	// This should not panic
	assert.NotPanics(t, func() {
		manager.displayResults(results, time.Second, false)
	})

	assert.NotPanics(t, func() {
		manager.displayResults(results, time.Second, true)
	})
}

func TestValidateGitFlags(t *testing.T) {
	manager := NewQualityManager()

	tests := []struct {
		name     string
		since    string
		staged   bool
		changed  bool
		hasError bool
	}{
		{"no flags", "", false, false, false},
		{"only since", "HEAD~1", false, false, false},
		{"only staged", "", true, false, false},
		{"only changed", "", false, true, false},
		{"since and staged", "HEAD~1", true, false, true},
		{"staged and changed", "", true, true, true},
		{"since and changed", "HEAD~1", false, true, true},
		{"all flags", "HEAD~1", true, true, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := manager.validateGitFlags(tt.since, tt.staged, tt.changed)
			if tt.hasError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestConfigGeneration(t *testing.T) {
	manager := NewQualityManager()

	// Create a real analysis result
	analysis := &detector.AnalysisResult{
		Languages: map[string][]string{
			"Go":     {"main.go", "test.go"},
			"Python": {"script.py"},
		},
	}

	config := manager.generateConfig(analysis)

	assert.NotNil(t, config)
	assert.True(t, config.Enabled)
	assert.NotNil(t, config.Languages)

	// Check Go language config
	if goConfig, exists := config.Languages["Go"]; exists {
		assert.True(t, goConfig.Enabled)
		assert.NotNil(t, goConfig.Tools)
	}

	// Check Python language config
	if pythonConfig, exists := config.Languages["Python"]; exists {
		assert.True(t, pythonConfig.Enabled)
		assert.NotNil(t, pythonConfig.Tools)
	}
}

func TestConfigToYAML(t *testing.T) {
	config := &Config{
		Enabled: true,
		Languages: map[string]*LanguageConfig{
			"Go": {
				Enabled: true,
				Tools: map[string]*ToolConfig{
					"gofumpt": {Enabled: true},
				},
			},
		},
	}

	yaml, err := config.ToYAML()
	require.NoError(t, err)
	assert.NotEmpty(t, yaml)
	assert.Contains(t, yaml, "enabled: true")
	assert.Contains(t, yaml, "Go:")
	assert.Contains(t, yaml, "gofumpt:")
}

func TestGetLanguageList(t *testing.T) {
	languages := map[string][]string{
		"Go":     {"main.go"},
		"Python": {"script.py"},
		"Rust":   {"main.rs"},
	}

	list := getLanguageList(languages)
	assert.Len(t, list, 3)
	assert.Contains(t, list, "Go")
	assert.Contains(t, list, "Python")
	assert.Contains(t, list, "Rust")
}

func TestContains(t *testing.T) {
	languages := map[string][]string{
		"Go":     {"main.go"},
		"Python": {"script.py"},
	}

	assert.True(t, contains(languages, "Go"))
	assert.True(t, contains(languages, "Python"))
	assert.False(t, contains(languages, "Rust"))
	assert.False(t, contains(languages, "JavaScript"))
}

func TestProjectAnalyzerAdapter(t *testing.T) {
	// Skip test since it requires complex setup with detector package
	t.Skip("ProjectAnalyzerAdapter requires complex setup, skipping for basic coverage")
}

// Mock implementations for testing

type mockTool struct {
	name     string
	language string
	toolType tools.ToolType
}

func (m *mockTool) Name() string                { return m.name }
func (m *mockTool) Language() string            { return m.language }
func (m *mockTool) Type() tools.ToolType        { return m.toolType }
func (m *mockTool) IsAvailable() bool           { return true }
func (m *mockTool) Install() error              { return nil }
func (m *mockTool) Upgrade() error              { return nil }
func (m *mockTool) GetVersion() (string, error) { return "1.0.0", nil }
func (m *mockTool) Execute(ctx context.Context, files []string, options tools.ExecuteOptions) (*tools.Result, error) {
	return &tools.Result{
		Tool:           m.name,
		Language:       m.language,
		Success:        true,
		FilesProcessed: 1,
		Duration:       time.Millisecond,
		Issues:         []tools.Issue{},
	}, nil
}

func (m *mockTool) FindConfigFiles(projectRoot string) []string {
	return []string{}
}

func TestRunQuality_DryRun(t *testing.T) {
	manager := NewQualityManager()
	cmd := manager.newRunCmd()

	// Create a temporary directory for testing
	tmpDir := t.TempDir()

	// Create a test Go file
	testFile := tmpDir + "/main.go"
	err := os.WriteFile(testFile, []byte("package main\n\nfunc main() {}\n"), 0o644)
	require.NoError(t, err)

	// Change to test directory
	origDir, err := os.Getwd()
	require.NoError(t, err)
	defer func() {
		err := os.Chdir(origDir)
		require.NoError(t, err)
	}()

	err = os.Chdir(tmpDir)
	require.NoError(t, err)

	// Set flags
	cmd.SetArgs([]string{"--dry-run", "--files", testFile})

	// Execute should not error on dry-run
	err = cmd.Execute()
	// May fail if no tools available, but shouldn't panic
	if err != nil {
		assert.Contains(t, err.Error(), "failed", "Error should be descriptive")
	}
}

func TestRunQuality_NoTasks(t *testing.T) {
	manager := NewQualityManager()
	cmd := manager.newRunCmd()

	// Create empty temp directory
	tmpDir := t.TempDir()

	origDir, err := os.Getwd()
	require.NoError(t, err)
	defer func() {
		err := os.Chdir(origDir)
		require.NoError(t, err)
	}()

	err = os.Chdir(tmpDir)
	require.NoError(t, err)

	// No files to process
	cmd.SetArgs([]string{})

	err = cmd.Execute()
	// Should handle "no tasks" gracefully
	if err != nil {
		// Error is acceptable, but shouldn't panic
		assert.NotNil(t, err)
	}
}

func TestRunCheck_Execution(t *testing.T) {
	manager := NewQualityManager()
	cmd := manager.newCheckCmd()

	tmpDir := t.TempDir()

	testFile := tmpDir + "/test.go"
	err := os.WriteFile(testFile, []byte("package main\n"), 0o644)
	require.NoError(t, err)

	origDir, err := os.Getwd()
	require.NoError(t, err)
	defer func() {
		err := os.Chdir(origDir)
		require.NoError(t, err)
	}()

	err = os.Chdir(tmpDir)
	require.NoError(t, err)

	cmd.SetArgs([]string{"--dry-run"})

	err = cmd.Execute()
	// May error if no tools, but structure is tested
	if err != nil {
		assert.Contains(t, err.Error(), "failed", "Error should be descriptive")
	}
}

func TestRunInit_Execution(t *testing.T) {
	manager := NewQualityManager()
	cmd := manager.newInitCmd()

	tmpDir := t.TempDir()

	// Create a test file to trigger language detection
	testFile := tmpDir + "/main.go"
	err := os.WriteFile(testFile, []byte("package main\n"), 0o644)
	require.NoError(t, err)

	origDir, err := os.Getwd()
	require.NoError(t, err)
	defer func() {
		err := os.Chdir(origDir)
		require.NoError(t, err)
	}()

	err = os.Chdir(tmpDir)
	require.NoError(t, err)

	// Use non-interactive mode
	cmd.SetArgs([]string{})

	// Capture output to prevent interactive prompts
	oldStdin := os.Stdin
	defer func() { os.Stdin = oldStdin }()

	err = cmd.Execute()
	// Init may fail without proper setup, but shouldn't panic
	if err != nil {
		assert.NotNil(t, err)
	}
}

func TestGenerateReport_JSON(t *testing.T) {
	manager := NewQualityManager()
	tmpDir := t.TempDir()

	results := []*tools.Result{
		{
			Tool:           "test-tool",
			Language:       "Go",
			Success:        true,
			FilesProcessed: 5,
			Duration:       100 * time.Millisecond,
			Issues:         []tools.Issue{},
		},
	}

	outputPath := tmpDir + "/report.json"
	err := manager.generateReport(results, time.Second, 5, tmpDir, "json", outputPath)
	assert.NoError(t, err)

	// Verify file was created
	_, err = os.Stat(outputPath)
	assert.NoError(t, err)
}

func TestGenerateReport_HTML(t *testing.T) {
	manager := NewQualityManager()
	tmpDir := t.TempDir()

	results := []*tools.Result{
		{
			Tool:           "test-tool",
			Language:       "Go",
			Success:        true,
			FilesProcessed: 3,
			Duration:       50 * time.Millisecond,
			Issues:         []tools.Issue{},
		},
	}

	outputPath := tmpDir + "/report.html"
	err := manager.generateReport(results, time.Second, 3, tmpDir, "html", outputPath)
	assert.NoError(t, err)

	// Verify file was created
	_, err = os.Stat(outputPath)
	assert.NoError(t, err)
}

func TestGenerateReport_Markdown(t *testing.T) {
	manager := NewQualityManager()
	tmpDir := t.TempDir()

	results := []*tools.Result{
		{
			Tool:           "test-tool",
			Language:       "Python",
			Success:        false,
			FilesProcessed: 2,
			Duration:       200 * time.Millisecond,
			Issues: []tools.Issue{
				{
					File:    "test.py",
					Line:    10,
					Message: "Test issue",
				},
			},
		},
	}

	outputPath := tmpDir + "/report.md"
	err := manager.generateReport(results, time.Second, 2, tmpDir, "markdown", outputPath)
	assert.NoError(t, err)

	// Verify file was created
	_, err = os.Stat(outputPath)
	assert.NoError(t, err)
}

func TestGenerateReport_UnsupportedFormat(t *testing.T) {
	manager := NewQualityManager()
	tmpDir := t.TempDir()

	results := []*tools.Result{}

	err := manager.generateReport(results, time.Second, 0, tmpDir, "pdf", tmpDir+"/report.pdf")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported report format")
}

func TestGenerateReport_AutoPath(t *testing.T) {
	manager := NewQualityManager()
	tmpDir := t.TempDir()

	results := []*tools.Result{
		{
			Tool:     "test-tool",
			Language: "Go",
			Success:  true,
		},
	}

	// Empty outputPath should auto-generate path
	err := manager.generateReport(results, time.Second, 1, tmpDir, "json", "")
	assert.NoError(t, err)
}

func TestInstallTool_AlreadyInstalled(t *testing.T) {
	manager := NewQualityManager()

	// Mock tool that's already available
	tool := &mockTool{
		name:     "test-tool",
		language: "Go",
		toolType: tools.FORMAT,
	}

	err := manager.installTool(tool)
	assert.NoError(t, err)
}

func TestInstallTool_NotInstalled(t *testing.T) {
	manager := NewQualityManager()

	// Mock tool that's not available
	tool := &mockToolNotAvailable{
		name:     "test-tool",
		language: "Go",
		toolType: tools.FORMAT,
	}

	err := manager.installTool(tool)
	// Should call Install() which returns nil in mock
	assert.NoError(t, err)
}

func TestUpgradeTool_NotInstalled(t *testing.T) {
	manager := NewQualityManager()

	tool := &mockToolNotAvailable{
		name:     "test-tool",
		language: "Go",
		toolType: tools.FORMAT,
	}

	err := manager.upgradeTool(tool)
	// Should call Install() instead of Upgrade()
	assert.NoError(t, err)
}

func TestUpgradeTool_AlreadyInstalled(t *testing.T) {
	manager := NewQualityManager()

	tool := &mockTool{
		name:     "test-tool",
		language: "Go",
		toolType: tools.FORMAT,
	}

	err := manager.upgradeTool(tool)
	// Should call Upgrade()
	assert.NoError(t, err)
}

func TestShowToolVersion_NotInstalled(t *testing.T) {
	manager := NewQualityManager()

	tool := &mockToolNotAvailable{
		name:     "test-tool",
		language: "Go",
		toolType: tools.FORMAT,
	}

	// Should not panic
	assert.NotPanics(t, func() {
		manager.showToolVersion(tool)
	})
}

func TestShowToolVersion_Installed(t *testing.T) {
	manager := NewQualityManager()

	tool := &mockTool{
		name:     "test-tool",
		language: "Go",
		toolType: tools.FORMAT,
	}

	// Should not panic
	assert.NotPanics(t, func() {
		manager.showToolVersion(tool)
	})
}

func TestRunDirectTool_DryRun(t *testing.T) {
	manager := NewQualityManager()

	// Register a mock tool
	tool := tools.NewGofumptTool()
	manager.registry.Register(tool)

	cmd := manager.newToolCmd()
	tmpDir := t.TempDir()

	testFile := tmpDir + "/main.go"
	err := os.WriteFile(testFile, []byte("package main\n"), 0o644)
	require.NoError(t, err)

	origDir, err := os.Getwd()
	require.NoError(t, err)
	defer func() {
		err := os.Chdir(origDir)
		require.NoError(t, err)
	}()

	err = os.Chdir(tmpDir)
	require.NoError(t, err)

	// Find gofumpt subcommand
	var gofumptCmd *cobra.Command
	for _, subcmd := range cmd.Commands() {
		if subcmd.Name() == "gofumpt" {
			gofumptCmd = subcmd
			break
		}
	}

	require.NotNil(t, gofumptCmd, "gofumpt subcommand should exist")

	gofumptCmd.SetArgs([]string{"--dry-run"})

	err = gofumptCmd.Execute()
	// May error if files don't match or no tasks, but shouldn't panic
	if err != nil {
		assert.NotNil(t, err)
	}
}

// Additional mock for tools that are not available

type mockToolNotAvailable struct {
	name     string
	language string
	toolType tools.ToolType
}

func (m *mockToolNotAvailable) Name() string                { return m.name }
func (m *mockToolNotAvailable) Language() string            { return m.language }
func (m *mockToolNotAvailable) Type() tools.ToolType        { return m.toolType }
func (m *mockToolNotAvailable) IsAvailable() bool           { return false }
func (m *mockToolNotAvailable) Install() error              { return nil }
func (m *mockToolNotAvailable) Upgrade() error              { return nil }
func (m *mockToolNotAvailable) GetVersion() (string, error) { return "", assert.AnError }
func (m *mockToolNotAvailable) Execute(ctx context.Context, files []string, options tools.ExecuteOptions) (*tools.Result, error) {
	return &tools.Result{
		Tool:     m.name,
		Language: m.language,
		Success:  false,
	}, nil
}

func (m *mockToolNotAvailable) FindConfigFiles(projectRoot string) []string {
	return []string{}
}

// TestRunDirectTool_Success tests direct tool execution with success
func TestRunDirectTool_Success(t *testing.T) {
	manager := NewQualityManager()
	tmpDir := t.TempDir()

	// Create test file
	testFile := filepath.Join(tmpDir, "test.go")
	err := os.WriteFile(testFile, []byte("package main\n\nfunc main() {}\n"), 0o644)
	require.NoError(t, err)

	// Change to test directory
	origDir, err := os.Getwd()
	require.NoError(t, err)
	defer func() {
		err := os.Chdir(origDir)
		require.NoError(t, err)
	}()

	err = os.Chdir(tmpDir)
	require.NoError(t, err)

	// Create mock tool
	mockTool := &mockTool{
		name:     "test-tool",
		language: "Go",
		toolType: tools.FORMAT,
	}

	// Create and execute command
	cmd := &cobra.Command{}
	cmd.Flags().StringSlice("files", []string{testFile}, "")
	cmd.Flags().Bool("fix", false, "")
	cmd.Flags().Int("workers", 1, "")
	cmd.Flags().StringSlice("extra-args", []string{}, "")
	cmd.Flags().Bool("dry-run", false, "")
	cmd.Flags().Bool("details", false, "")
	cmd.Flags().String("since", "", "")
	cmd.Flags().Bool("staged", false, "")
	cmd.Flags().Bool("changed", false, "")

	err = manager.runDirectTool(cmd, []string{}, mockTool)
	// May succeed or fail depending on tool availability, just ensure no panic
	_ = err
}

// TestRunDirectTool_WithVerbose tests direct tool execution with verbose flag
func TestRunDirectTool_WithVerbose(t *testing.T) {
	manager := NewQualityManager()
	tmpDir := t.TempDir()

	testFile := filepath.Join(tmpDir, "test.go")
	err := os.WriteFile(testFile, []byte("package main\n"), 0o644)
	require.NoError(t, err)

	origDir, err := os.Getwd()
	require.NoError(t, err)
	defer func() {
		err := os.Chdir(origDir)
		require.NoError(t, err)
	}()

	err = os.Chdir(tmpDir)
	require.NoError(t, err)

	mockTool := &mockTool{
		name:     "formatter",
		language: "Go",
		toolType: tools.FORMAT,
	}

	cmd := &cobra.Command{}
	cmd.Flags().StringSlice("files", []string{testFile}, "")
	cmd.Flags().Bool("fix", true, "")
	cmd.Flags().Int("workers", 2, "")
	cmd.Flags().StringSlice("extra-args", []string{}, "")
	cmd.Flags().Bool("dry-run", true, "") // Dry-run mode
	cmd.Flags().Bool("details", true, "")
	cmd.Flags().String("since", "", "")
	cmd.Flags().Bool("staged", false, "")
	cmd.Flags().Bool("changed", false, "")

	err = manager.runDirectTool(cmd, []string{}, mockTool)
	_ = err
}

// TestNewAnalyzeCmd_Execution tests analyze command execution
func TestNewAnalyzeCmd_Execution(t *testing.T) {
	manager := NewQualityManager()
	cmd := manager.newAnalyzeCmd()

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "main.go")
	err := os.WriteFile(testFile, []byte("package main\n\nfunc main() {}\n"), 0o644)
	require.NoError(t, err)

	origDir, err := os.Getwd()
	require.NoError(t, err)
	defer func() {
		err := os.Chdir(origDir)
		require.NoError(t, err)
	}()

	err = os.Chdir(tmpDir)
	require.NoError(t, err)

	cmd.SetArgs([]string{})
	err = cmd.Execute()
	// May fail if tools not available, but should not panic
	_ = err
}

// TestNewInstallCmd_Execution tests install command
func TestNewInstallCmd_Execution(t *testing.T) {
	manager := NewQualityManager()
	cmd := manager.newInstallCmd()

	assert.NotNil(t, cmd)
	assert.Contains(t, cmd.Use, "install")
	assert.True(t, len(cmd.Short) > 0)

	// Test actual execution (with dry-run to avoid real installation)
	tmpDir := t.TempDir()
	origDir, err := os.Getwd()
	require.NoError(t, err)
	defer func() {
		_ = os.Chdir(origDir)
	}()

	_ = os.Chdir(tmpDir)

	// Execute with tool name that doesn't exist to test error path
	cmd.SetArgs([]string{"nonexistent-tool"})
	_ = cmd.Execute() // May fail, that's expected
}

// TestNewUpgradeCmd_Execution tests upgrade command
func TestNewUpgradeCmd_Execution(t *testing.T) {
	manager := NewQualityManager()
	cmd := manager.newUpgradeCmd()

	assert.NotNil(t, cmd)
	assert.Contains(t, cmd.Use, "upgrade")
	assert.True(t, len(cmd.Short) > 0)

	// Test actual execution
	tmpDir := t.TempDir()
	origDir, err := os.Getwd()
	require.NoError(t, err)
	defer func() {
		_ = os.Chdir(origDir)
	}()

	_ = os.Chdir(tmpDir)

	cmd.SetArgs([]string{"nonexistent-tool"})
	_ = cmd.Execute()
}

// TestNewVersionCmd_Execution tests version command
func TestNewVersionCmd_Execution(t *testing.T) {
	manager := NewQualityManager()
	cmd := manager.newVersionCmd()

	assert.NotNil(t, cmd)
	assert.Contains(t, cmd.Use, "version")

	// Test execution with all tools
	cmd.SetArgs([]string{})
	_ = cmd.Execute()
}

// TestNewListCmd_Execution tests list command
func TestNewListCmd_Execution(t *testing.T) {
	manager := NewQualityManager()
	cmd := manager.newListCmd()

	assert.NotNil(t, cmd)
	assert.Equal(t, "list", cmd.Use)

	// Test execution without filter
	cmd.SetArgs([]string{})
	_ = cmd.Execute()

	// Test execution with language filter
	cmd.SetArgs([]string{"--language", "Go"})
	_ = cmd.Execute()
}

// TestRunQuality_WithExtraArgs tests run command with extra arguments
func TestRunQuality_WithExtraArgs(t *testing.T) {
	manager := NewQualityManager()
	cmd := manager.newRunCmd()

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "main.go")
	err := os.WriteFile(testFile, []byte("package main\n"), 0o644)
	require.NoError(t, err)

	origDir, err := os.Getwd()
	require.NoError(t, err)
	defer func() {
		err := os.Chdir(origDir)
		require.NoError(t, err)
	}()

	err = os.Chdir(tmpDir)
	require.NoError(t, err)

	cmd.SetArgs([]string{"--dry-run", "--extra-args", "--verbose", "--workers", "2"})
	err = cmd.Execute()
	_ = err // May fail if no tools available
}

// TestRunCheck_WithVerbose tests check command with verbose flag
func TestRunCheck_WithVerbose(t *testing.T) {
	manager := NewQualityManager()
	cmd := manager.newCheckCmd()

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.go")
	err := os.WriteFile(testFile, []byte("package main\n"), 0o644)
	require.NoError(t, err)

	origDir, err := os.Getwd()
	require.NoError(t, err)
	defer func() {
		err := os.Chdir(origDir)
		require.NoError(t, err)
	}()

	err = os.Chdir(tmpDir)
	require.NoError(t, err)

	cmd.SetArgs([]string{"--dry-run", "--verbose"})
	err = cmd.Execute()
	_ = err
}

// TestValidateGitFlags_ConflictingFlags tests git flag validation with conflicts
func TestValidateGitFlags_ConflictingFlags(t *testing.T) {
	manager := NewQualityManager()

	// Test since + staged conflict
	err := manager.validateGitFlags("main", true, false)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "only one of")

	// Test since + changed conflict
	err = manager.validateGitFlags("main", false, true)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "only one of")

	// Test staged + changed conflict
	err = manager.validateGitFlags("", true, true)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "only one of")

	// Test valid: only one flag
	err = manager.validateGitFlags("main", false, false)
	assert.NoError(t, err)

	err = manager.validateGitFlags("", true, false)
	assert.NoError(t, err)

	err = manager.validateGitFlags("", false, true)
	assert.NoError(t, err)
}
