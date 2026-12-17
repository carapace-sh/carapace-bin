package cmd

import (
	"strings"

	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "lintlang",
	Short: "Lint AI agent configuration and instructions",
	Long:  "https://lintlang.ai/",
	Run:   func(cmd *cobra.Command, args []string) {},
}

var scanCmd = &cobra.Command{
	Use:   "scan [files...]",
	Short: "Scan agent configurations and instruction files",
	Run:   func(cmd *cobra.Command, args []string) {},
}

var patternsCmd = &cobra.Command{
	Use:   "patterns",
	Short: "List diagnostic patterns",
	Run:   func(cmd *cobra.Command, args []string) {},
}

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Add a pinned LintLang integration to the repository",
	Run:   func(cmd *cobra.Command, args []string) {},
}

var preflightCmd = &cobra.Command{
	Use:   "preflight [source]",
	Short: "Inspect one prompt with explicit context",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	carapace.Gen(rootCmd).Standalone()
	rootCmd.PersistentFlags().BoolP("help", "h", false, "show help")
	rootCmd.Flags().Bool("version", false, "show the version")
	fileOrStdin := carapace.Batch(carapace.ActionValues("-"), carapace.ActionFiles()).ToA()

	carapace.Gen(scanCmd).Standalone()
	scanCmd.Flags().Bool("allow-empty", false, "allow a scan that inspects zero files")
	scanCmd.Flags().Bool("allow-uninspected", false, "allow skipped inputs")
	scanCmd.Flags().Bool("backup", false, "save original bytes before applying a fix")
	scanCmd.Flags().String("baseline", "", "suppress findings in a reviewed baseline")
	scanCmd.Flags().String("discover", "", "scan recognized instruction files under an optional root")
	scanCmd.Flags().Bool("dry-run", false, "show the fix diff without writing files")
	scanCmd.Flags().StringArray("exclude", nil, "exclude inputs that match these globs")
	scanCmd.Flags().String("fail-on", "", "fail on the given verdict")
	scanCmd.Flags().Float64("fail-under", 0, "fail below the given quality score")
	scanCmd.Flags().Bool("fix", false, "apply the supported standalone rewrite")
	scanCmd.Flags().StringP("format", "f", "terminal", "set the output format")
	scanCmd.Flags().String("min-severity", "info", "set the minimum finding severity")
	scanCmd.Flags().Bool("no-suggestions", false, "hide fix suggestions")
	scanCmd.Flags().Bool("orchestration", false, "check for opposing directives across files")
	scanCmd.Flags().StringArrayP("patterns", "p", nil, "check only the selected diagnostic patterns")
	scanCmd.Flags().Bool("show-all", false, "show all terminal findings")
	scanCmd.Flags().String("stdin-filename", "", "set the virtual path for standard input")
	scanCmd.Flags().String("write-baseline", "", "write findings to a new baseline")
	scanCmd.Flag("discover").NoOptDefVal = "."
	scanCmd.Flag("exclude").Nargs = -1
	scanCmd.Flag("patterns").Nargs = -1
	scanCmd.MarkFlagsMutuallyExclusive("baseline", "write-baseline")
	scanCmd.MarkFlagsMutuallyExclusive("fix", "orchestration")
	scanCmd.MarkFlagsMutuallyExclusive("orchestration", "stdin-filename")
	rootCmd.AddCommand(scanCmd)
	carapace.Gen(scanCmd).FlagCompletion(carapace.ActionMap{
		"baseline":       carapace.ActionFiles(),
		"discover":       carapace.ActionDirectories(),
		"fail-on":        carapace.ActionValues("fail", "review"),
		"format":         carapace.ActionValues("gitlab", "json", "markdown", "sarif", "terminal"),
		"min-severity":   carapace.ActionValues("critical", "high", "info", "low", "medium"),
		"patterns":       carapace.ActionValues("H1", "H2", "H3", "H4", "H5", "H6", "H7"),
		"write-baseline": carapace.ActionFiles(),
	})
	carapace.Gen(scanCmd).PositionalAnyCompletion(fileOrStdin)
	carapace.Gen(scanCmd).DashAnyCompletion(fileOrStdin)
	carapace.Gen(scanCmd).PreRun(func(cmd *cobra.Command, args []string) {
		completion, dashCompletion := fileOrStdin, fileOrStdin
		patterns, exclude := cmd.Flag("patterns"), cmd.Flag("exclude")
		patterns.Nargs, exclude.Nargs = -1, -1
		// An attached pattern or exclude value takes one argument in argparse.
		for i, arg := range args {
			if arg == "--" || i == len(args)-1 {
				break
			}
			switch {
			case arg == "--orchestration":
				completion, dashCompletion = carapace.ActionFiles(), carapace.ActionFiles()
			case arg == "--discover" && i == len(args)-2:
				// Carapace sees a space-separated optional root as a positional.
				completion = carapace.ActionDirectories()
			case arg == "--patterns" || arg == "-p":
				patterns.Nargs = -1
			case strings.HasPrefix(arg, "--patterns=") || strings.HasPrefix(arg, "-p"):
				patterns.Nargs = 0
			case arg == "--exclude":
				exclude.Nargs = -1
			case strings.HasPrefix(arg, "--exclude="):
				exclude.Nargs = 0
			}
		}
		carapace.Gen(cmd).PositionalAnyCompletion(completion)
		carapace.Gen(cmd).DashAnyCompletion(dashCompletion)
	})

	carapace.Gen(patternsCmd).Standalone()
	rootCmd.AddCommand(patternsCmd)

	carapace.Gen(initCmd).Standalone()
	initCmd.Flags().Bool("advisory", false, "report findings without blocking the GitHub workflow")
	initCmd.Flags().Bool("force", false, "replace an existing LintLang workflow")
	initCmd.Flags().Bool("github", false, "create a GitHub Actions workflow")
	initCmd.Flags().String("path", "", "scan a repository-relative file or directory")
	rootCmd.AddCommand(initCmd)
	carapace.Gen(initCmd).FlagCompletion(carapace.ActionMap{
		"path": carapace.ActionFiles(),
	})

	carapace.Gen(preflightCmd).Standalone()
	preflightCmd.Flags().String("apply", "", "apply one correction in memory")
	preflightCmd.Flags().String("context", "", "read a context contract from JSON")
	preflightCmd.Flags().StringP("format", "f", "terminal", "set the output format")
	preflightCmd.Flags().Bool("include-snippets", false, "include raw evidence and diffs")
	preflightCmd.Flags().String("language", "", "declare the prompt language")
	preflightCmd.Flags().String("override", "", "record an override for one finding")
	preflightCmd.Flags().String("reason", "", "provide a reason for the override")
	rootCmd.AddCommand(preflightCmd)
	carapace.Gen(preflightCmd).FlagCompletion(carapace.ActionMap{
		"context":  carapace.ActionFiles(),
		"format":   carapace.ActionValues("json", "terminal"),
		"language": carapace.ActionValues("en"),
	})
	carapace.Gen(preflightCmd).PositionalCompletion(fileOrStdin)
	carapace.Gen(preflightCmd).DashCompletion(fileOrStdin)
}
