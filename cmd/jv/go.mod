module github.com/santhosh-tekuri/jsonschema/cmd/jv

go 1.26

require (
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3
	github.com/spf13/pflag v1.1.0
	gopkg.in/yaml.v3 v3.0.1
)

require golang.org/x/text v0.45.0 // indirect

// replace github.com/santhosh-tekuri/jsonschema/v6 v6.0.3 => ../..
