package cmd

import (
	"strings"

	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var scanCmd = &cobra.Command{
	Use:   "scan [files...]",
	Short: "Scan agent configs and embedded language in Python pipelines",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(scanCmd).Standalone()

	scanCmd.Flags().Bool("allow-empty", false, "allow a scan that inspects zero files")
	scanCmd.Flags().Bool("allow-uninspected", false, "allow skipped inputs")
	scanCmd.Flags().StringArray("also-discover", nil, "also select this exact filename during discovery")
	scanCmd.Flags().Bool("backup", false, "save original bytes before applying a fix")
	scanCmd.Flags().String("baseline", "", "suppress findings in a reviewed baseline")
	scanCmd.Flags().String("discover", "", "scan recognized instruction files under an optional root")
	scanCmd.Flags().Bool("dry-run", false, "show the fix diff without writing files")
	scanCmd.Flags().StringArray("exclude", nil, "exclude inputs that match these globs")
	scanCmd.Flags().String("fail-on", "", "fail on the given verdict")
	scanCmd.Flags().Float64("fail-under", 0, "fail below the given quality score")
	scanCmd.Flags().Bool("fix", false, "apply the supported standalone rewrite")
	scanCmd.Flags().StringP("format", "f", "terminal", "set the output format")
	scanCmd.Flags().Bool("git-index", false, "discover instructions in the Git index")
	scanCmd.Flags().Bool("independent-roots", false, "treat each positional directory as a separate discovery root")
	scanCmd.Flags().String("min-severity", "info", "set the minimum finding severity")
	scanCmd.Flags().Bool("no-suggestions", false, "hide fix suggestions")
	scanCmd.Flags().Bool("orchestration", false, "check for opposing directives across files")
	scanCmd.Flags().StringArrayP("patterns", "p", nil, "check only the selected diagnostic patterns")
	scanCmd.Flags().Bool("priority-claims", false, "check for competing priority claims across files")
	scanCmd.Flags().Bool("repeated-directives", false, "check for identical directives in three or more files")
	scanCmd.Flags().StringArray("require-directive", nil, "require standalone directive text in instruction files")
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
		"baseline":     carapace.ActionFiles(),
		"discover":     carapace.ActionDirectories(),
		"exclude":      carapace.ActionFiles(),
		"fail-on":      carapace.ActionValues("fail", "review"),
		"format":       carapace.ActionValues("gitlab", "json", "markdown", "review", "sarif", "terminal"),
		"min-severity": carapace.ActionValues("critical", "high", "info", "low", "medium"),
		"patterns": carapace.ActionValuesDescribed(
			"H1", "Tool Description Ambiguity",
			"H2", "Missing Constraint Scaffolding",
			"H3", "Schema-Intent Mismatch",
			"H4", "Context Boundary Erosion",
			"H5", "Implicit Instruction Failure",
			"H6", "Template Format Contract Violation",
			"H7", "Role Confusion",
		),
		"write-baseline": carapace.ActionFiles(),
	})

	carapace.Gen(scanCmd).PositionalAnyCompletion(
		carapace.Batch(
			carapace.ActionValues("-"),
			carapace.ActionFiles(),
		).ToA(),
	)
	carapace.Gen(scanCmd).DashAnyCompletion(
		carapace.ActionPositional(scanCmd),
	)
	carapace.Gen(scanCmd).PreRun(func(cmd *cobra.Command, args []string) {
		// The greedy flags stop consuming values when given in attached form.
		for i, arg := range args {
			if arg == "--" || i == len(args)-1 {
				break
			}
			switch {
			case arg == "--patterns" || arg == "-p":
				cmd.Flag("patterns").Nargs = -1
			case strings.HasPrefix(arg, "--patterns=") || strings.HasPrefix(arg, "-p"):
				cmd.Flag("patterns").Nargs = 0
			case arg == "--exclude":
				cmd.Flag("exclude").Nargs = -1
			case strings.HasPrefix(arg, "--exclude="):
				cmd.Flag("exclude").Nargs = 0
			case arg == "--discover" && i == len(args)-2:
				// Carapace completes the optional ROOT of --discover as a positional.
				carapace.Gen(cmd).PositionalAnyCompletion(carapace.ActionDirectories())
			}
		}
	})
}
