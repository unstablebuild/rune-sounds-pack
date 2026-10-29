module github.com/unstablebuild/rune-sounds-pack/tests

go 1.22

// Match Rune's audio decoders.
replace github.com/hajimehoshi/ebiten/v2 => github.com/unstablebuild/ebiten/v2 v2.7.5-ub.33

require (
	github.com/hajimehoshi/ebiten/v2 v2.7.4
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/ebitengine/oto/v3 v3.2.0 // indirect
	github.com/ebitengine/purego v0.8.3 // indirect
	github.com/hajimehoshi/go-mp3 v0.3.4 // indirect
	golang.org/x/sys v0.20.0 // indirect
)
