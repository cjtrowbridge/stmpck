module ebe-boilerplate

go 1.26.4

replace blunder => ./third_party/blunder

require (
	blunder v0.0.0
	github.com/hajimehoshi/ebiten/v2 v2.9.9
	github.com/pion/opus v0.1.0
	github.com/tetratelabs/wazero v1.12.0
	golang.design/x/clipboard v0.7.0
	golang.org/x/image v0.31.0
)

require (
	github.com/ebitengine/gomobile v0.0.0-20250923094054-ea854a63cce1 // indirect
	github.com/ebitengine/hideconsole v1.0.0 // indirect
	github.com/ebitengine/oto/v3 v3.4.0 // indirect
	github.com/ebitengine/purego v0.9.0 // indirect
	github.com/jezek/xgb v1.1.1 // indirect
	golang.org/x/exp v0.0.0-20220518171630-0b5c67f07fdf // indirect
	golang.org/x/mobile v0.0.0-20230301163155-e0f57694e12c // indirect
	golang.org/x/sync v0.17.0 // indirect
	golang.org/x/sys v0.44.0 // indirect
	golang.org/x/text v0.29.0 // indirect
)
