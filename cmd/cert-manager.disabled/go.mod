module github.com/hoep/privycs/cmd/cert-manager

go 1.24.0

require (
	github.com/hoep/privycs/pkg/certmanager v0.0.0
	google.golang.org/grpc v1.76.0
)

require (
	github.com/golang/protobuf v1.5.4 // indirect
	golang.org/x/net v0.46.0 // indirect
	golang.org/x/sys v0.37.0 // indirect
	golang.org/x/text v0.30.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20251007200510-49b9836ed3ff // indirect
	google.golang.org/protobuf v1.36.10 // indirect
)

replace github.com/hoep/privycs/pkg/certmanager => ../../pkg/certmanager
