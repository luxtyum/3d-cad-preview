module cadpreview

go 1.25.0

require github.com/tetratelabs/wazero v1.9.0

require golang.org/x/sys v0.44.0 // indirect

replace github.com/tetratelabs/wazero => ./third_party/wazero

replace golang.org/x/sys => ./third_party/sys
