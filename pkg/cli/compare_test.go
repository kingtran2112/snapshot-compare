package cli

import (
	"testing"
)

func TestCompareCmd_Flags(t *testing.T) {
	// Test that compare command has expected flags
	flags := compareCmd.Flags()

	// Check before flag
	beforeFlag := flags.Lookup("before")
	if beforeFlag == nil {
		t.Error("Expected 'before' flag to exist")
	}

	// Check after flag
	afterFlag := flags.Lookup("after")
	if afterFlag == nil {
		t.Error("Expected 'after' flag to exist")
	}

	// Check output flag
	outputFlag := flags.Lookup("output")
	if outputFlag == nil {
		t.Error("Expected 'output' flag to exist")
	}

	// Check verbose flag
	verboseFlag := flags.Lookup("verbose")
	if verboseFlag == nil {
		t.Error("Expected 'verbose' flag to exist")
	}
	if verboseFlag.Shorthand != "v" {
		t.Errorf("Expected verbose shorthand 'v', got %q", verboseFlag.Shorthand)
	}

	// Check detail-limit flag with default
	detailLimitFlag := flags.Lookup("detail-limit")
	if detailLimitFlag == nil {
		t.Error("Expected 'detail-limit' flag to exist")
	}
	if detailLimitFlag.DefValue != "10" {
		t.Errorf("Expected detail-limit default '10', got %q", detailLimitFlag.DefValue)
	}
}

func TestCompareCmd_Usage(t *testing.T) {
	if compareCmd.Use != "compare" {
		t.Errorf("Expected Use 'compare', got %q", compareCmd.Use)
	}

	if compareCmd.Short == "" {
		t.Error("Expected Short description to be set")
	}

	if compareCmd.Long == "" {
		t.Error("Expected Long description to be set")
	}

	if compareCmd.Example == "" {
		t.Error("Expected Example to be set")
	}
}

func TestRootCmd_Subcommands(t *testing.T) {
	// Verify root command has capture and compare subcommands
	commands := rootCmd.Commands()

	hasCapture := false
	hasCompare := false

	for _, cmd := range commands {
		switch cmd.Use {
		case "capture":
			hasCapture = true
		case "compare":
			hasCompare = true
		}
	}

	if !hasCapture {
		t.Error("Expected 'capture' subcommand to be registered")
	}

	if !hasCompare {
		t.Error("Expected 'compare' subcommand to be registered")
	}
}

func TestRootCmd_Version(t *testing.T) {
	if rootCmd.Version == "" {
		t.Error("Expected version to be set")
	}
}
