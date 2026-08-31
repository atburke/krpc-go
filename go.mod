module github.com/atburke/krpc-go

go 1.25

require (
	github.com/dave/jennifer v1.7.1
	github.com/mitchellh/go-wordwrap v1.0.1
	github.com/stretchr/testify v1.12.1
	github.com/ztrue/tracerr v0.4.0
	google.golang.org/protobuf v1.36.12
)

require go.yaml.in/yaml/v3 v3.0.5 // indirect

tool (
	google.golang.org/protobuf
	google.golang.org/protobuf/cmd/protoc-gen-go
)
