module github.com/masutaka/github-nippou/v4

go 1.26.0

toolchain go1.27.4

require (
	github.com/google/go-github/v93 v93.0.0
	github.com/rakyll/statik v0.1.8
	github.com/skratchdot/open-golang v0.0.0-20200116055534-eef842397966
	github.com/spf13/cobra v1.10.2
	go.yaml.in/yaml/v4 v4.0.0
	golang.org/x/oauth2 v0.38.0
)

require (
	github.com/Songmu/gocredits v1.1.0 // indirect
	github.com/google/go-querystring v1.2.0 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/spf13/pflag v1.0.9 // indirect
	golang.org/x/lint v0.0.0-20241112194109-818c5a804067 // indirect
	golang.org/x/tools v0.0.0-20200130002326-2f3ba24bd6e7 // indirect
)

tool (
	github.com/Songmu/gocredits/cmd/gocredits
	github.com/rakyll/statik
	golang.org/x/lint/golint
)
