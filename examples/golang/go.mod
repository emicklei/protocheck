module golang

replace github.com/emicklei/protocheck => ../..

go 1.26.0

require (
	cel.dev/cel-go v0.33.5
	github.com/emicklei/protocheck v0.7.4
	google.golang.org/protobuf v1.36.12
)

require (
	cel.dev/expr v0.27.0 // indirect
	github.com/antlr4-go/antlr/v4 v4.13.1 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/exp v0.0.0-20261221221335-b60be12c2001 // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20261221170044-6871568f69e5 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261221170044-6871568f69e5 // indirect
)
