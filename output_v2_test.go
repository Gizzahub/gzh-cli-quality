package quality

import (
	"strings"
	"testing"

	"github.com/gizzahub/gzh-cli-core/cli"
	"github.com/spf13/cobra"
)

func TestCLIOutputPolicy(t *testing.T) {
	root := NewQualityCmd()
	cli.DeclareCobraBuiltins(root)
	if err := cli.ValidateOutputTree(root); err != nil {
		t.Fatal(err)
	}
	missing := &cobra.Command{Use: "unclassified-output", Hidden: true}
	root.AddCommand(missing)
	defer root.RemoveCommand(missing)
	if cli.ValidateOutputTree(root) == nil {
		t.Fatal("unclassified hidden command accepted")
	}
}

func TestDocumentConflictBeforeExecution(t *testing.T) {
	root := NewQualityCmd()
	root.SilenceErrors = true
	root.SetArgs([]string{"list", "--json", "--summary", "--full"})
	if err := root.Execute(); err == nil || !strings.Contains(err.Error(), "--summary") {
		t.Fatalf("conflicting selections: %v", err)
	}
}
