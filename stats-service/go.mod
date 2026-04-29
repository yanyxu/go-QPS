module demo/stats-service

go 1.25.0

require (
	demo/common v0.0.0-00010101000000-000000000000
	github.com/go-sql-driver/mysql v1.9.3
	google.golang.org/grpc v1.64.0
)

require (
	filippo.io/edwards25519 v1.1.0 // indirect
	golang.org/x/net v0.51.0 // indirect
	golang.org/x/sys v0.41.0 // indirect
	golang.org/x/text v0.34.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20240318140521-94a12d6c2237 // indirect
	google.golang.org/protobuf v1.36.10 // indirect
)

replace demo/common => ../common
