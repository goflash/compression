module main

go 1.23.10

replace github.com/goflash/compression => ../..

require (
	github.com/goflash/compression v0.0.0-00010101000000-000000000000
	github.com/goflash/flash/v2 v2.0.0-beta.6
)

require (
	github.com/andybalholm/brotli v1.2.0 // indirect
	github.com/julienschmidt/httprouter v1.3.0 // indirect
	github.com/mitchellh/mapstructure v1.5.0 // indirect
)
