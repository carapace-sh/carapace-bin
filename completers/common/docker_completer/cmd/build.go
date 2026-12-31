package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var buildCmd = &cobra.Command{
	Use:     "build [OPTIONS] PATH | URL | -",
	Short:   "Build an image from a Dockerfile",
	GroupID: "common",
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(buildCmd).Standalone()

	buildCmd.Flags().String("add-host", "", "Add a custom host-to-IP mapping (\"host:ip\")")
	buildCmd.Flags().String("build-arg", "", "Set build-time variables")
	buildCmd.Flags().StringSlice("cache-from", nil, "Images to consider as cache sources")
	buildCmd.Flags().String("cgroup-parent", "", "Set the parent cgroup for the \"RUN\" instructions during build")
	buildCmd.Flags().Bool("compress", false, "Compress the build context using gzip")
	buildCmd.Flags().String("cpu-period", "", "Limit the CPU CFS (Completely Fair Scheduler) period")
	buildCmd.Flags().String("cpu-quota", "", "Limit the CPU CFS (Completely Fair Scheduler) quota")
	buildCmd.Flags().StringP("cpu-shares", "c", "", "CPU shares (relative weight)")
	buildCmd.Flags().String("cpuset-cpus", "", "CPUs in which to allow execution (0-3, 0,1)")
	buildCmd.Flags().String("cpuset-mems", "", "MEMs in which to allow execution (0-3, 0,1)")
	buildCmd.Flags().Bool("disable-content-trust", false, "Skip image verification (deprecated)")
	buildCmd.Flags().StringP("file", "f", "", "Name of the Dockerfile (Default is \"PATH/Dockerfile\")")
	buildCmd.Flags().Bool("force-rm", false, "Always remove intermediate containers")
	buildCmd.Flags().String("iidfile", "", "Write the image ID to the file")
	buildCmd.Flags().String("isolation", "", "Container isolation technology")
	buildCmd.Flags().String("label", "", "Set metadata for an image")
	buildCmd.Flags().StringP("memory", "m", "", "Memory limit")
	buildCmd.Flags().String("memory-swap", "", "Swap limit equal to memory plus swap: -1 to enable unlimited swap")
	buildCmd.Flags().String("network", "", "Set the networking mode for the RUN instructions during build")
	buildCmd.Flags().Bool("no-cache", false, "Do not use cache when building the image")
	buildCmd.Flags().String("platform", "", "Set platform if server is multi-platform capable")
	buildCmd.Flags().Bool("pull", false, "Always attempt to pull a newer version of the image")
	buildCmd.Flags().BoolP("quiet", "q", false, "Suppress the build output and print image ID on success")
	buildCmd.Flags().Bool("rm", false, "Remove intermediate containers after a successful build")
	buildCmd.Flags().StringSlice("security-opt", nil, "Security options")
	buildCmd.Flags().String("shm-size", "", "Size of \"/dev/shm\"")
	buildCmd.Flags().Bool("squash", false, "Squash newly built layers into a single new layer")
	buildCmd.Flags().StringP("tag", "t", "", "Name and optionally a tag in the \"name:tag\" format")
	buildCmd.Flags().String("target", "", "Set the target build stage to build.")
	buildCmd.Flags().String("ulimit", "", "Ulimit options")
	buildCmd.Flag("disable-content-trust").Hidden = true

	rootCmd.AddCommand(buildCmd)

	carapace.Gen(buildCmd).FlagCompletion(carapace.ActionMap{
		"file":      carapace.ActionFiles(),
		"iidfile":   carapace.ActionFiles(),
		"isolation": carapace.ActionValues("default", "hyperv", "process"),
		"network":   carapace.ActionValues("bridge", "container", "host", "none"),
	})

	carapace.Gen(buildCmd).PositionalCompletion(
		carapace.ActionFiles(),
	)
}
