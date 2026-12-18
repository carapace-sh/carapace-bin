module github.com/carapace-sh/carapace-bin

go 1.26.2

require (
	github.com/carapace-sh/carapace v1.18.2
	github.com/carapace-sh/carapace-bridge v1.8.2
	github.com/carapace-sh/carapace-jjlex v0.2.0
	github.com/carapace-sh/carapace-jq v0.0.4
	github.com/carapace-sh/carapace-pnpm v0.0.2
	github.com/carapace-sh/carapace-selfupdate v0.1.0
	github.com/carapace-sh/carapace-shlex/v2 v2.1.5
	github.com/carapace-sh/carapace-spec v1.10.2
	github.com/carapace-sh/carapace-ssh v0.0.1
	github.com/micromdm/plist v0.4.0
	github.com/pelletier/go-toml v1.9.5
	github.com/spf13/cobra v1.10.2
	github.com/spf13/pflag v1.1.0
	go.yaml.in/yaml/v3 v3.0.6
	golang.org/x/mod v0.44.0
	gopkg.in/ini.v1 v1.68.0
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/kr/pretty v0.1.0 // indirect
	github.com/pelletier/go-toml/v2 v2.4.3 // indirect
	gopkg.in/check.v1 v1.0.0-20180628173108-788fd7840127 // indirect
)

replace github.com/spf13/pflag => github.com/carapace-sh/carapace-pflag v1.3.0

replace github.com/carapace-sh/carapace => github.com/carapace-sh/carapace v1.18.3-0.20261218181544-1a6ff1860410
