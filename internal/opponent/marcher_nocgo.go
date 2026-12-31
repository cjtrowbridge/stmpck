//go:build !cgo && !js

package opponent

import (
	"context"
	_ "embed"
	"runtime"
	"sync"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

// Windows builds without a C compiler. Run the same bundled scalar module
// as the browser. Names are from assignWasmExports and wasmImports in its JS.
//
//go:embed browser/marcher-scalar.wasm
var binaryMarcher []byte

//go:embed wazero.txt
var wazeroNotice string

// Compile once on first use. Close each instance after its move to release
// the linear memory and ensure no history survives between games.
var compiledMarcher = sync.OnceValues(func() (wazero.Runtime, wazero.CompiledModule) {
	runtime.KeepAlive(wazeroNotice)
	ctx := context.Background()
	r := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfig().WithMemoryLimitPages(2048))
	host := r.NewHostModuleBuilder("a")
	bind := func(name string, f any) { host.NewFunctionBuilder().WithFunc(f).Export(name) }
	bind("a", func(uint32, float64) uint32 { return 52 }) // no interval timers
	bind("b", func(_ context.Context, m api.Module, size uint32) uint32 {
		memory := m.Memory()
		if size <= memory.Size() {
			return 1
		}
		if _, ok := memory.Grow(uint32((uint64(size) - uint64(memory.Size()) + 65535) / 65536)); ok {
			return 1
		}
		return 0
	})
	bind("c", func(uint32, uint32, uint32, uint32) uint32 { return 8 }) // no output streams
	exit := func(uint32) { panic("Marcher exited") }
	bind("d", exit)
	bind("e", func() {})
	bind("f", func() { panic("Marcher aborted") })
	start := time.Now()
	bind("g", func(_ context.Context, m api.Module, _ uint32, _ uint64, ptr uint32) uint32 {
		if !m.Memory().WriteUint64Le(ptr, uint64(time.Since(start))) {
			return 21
		}
		return 0
	})
	bind("h", func(uint32, uint32, uint32) {}) // iteration progress
	bind("i", exit)
	if _, err := host.Instantiate(ctx); err != nil {
		panic(err)
	}
	module, err := r.CompileModule(ctx, binaryMarcher)
	if err != nil {
		panic(err)
	}
	return r, module
})

func marcher(bits [4]uint64, player, chain, depth, ms int) int {
	ctx := context.Background()
	r, compiled := compiledMarcher()
	mod, err := r.InstantiateModule(ctx, compiled, wazero.NewModuleConfig().WithName("").WithStartFunctions("k"))
	if err != nil {
		panic(err)
	}
	defer mod.Close(ctx)
	result, err := mod.ExportedFunction("q").Call(ctx, bits[0], bits[1], bits[2], bits[3], uint64(player), api.EncodeF64(float64(ms)/1000), uint64(depth), uint64(uint32(chain)))
	if err != nil {
		panic(err)
	}
	return int(api.DecodeI32(result[0]))
}
