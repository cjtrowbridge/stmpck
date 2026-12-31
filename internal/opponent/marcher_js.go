package opponent

import (
	_ "embed"
	"strconv"
	"syscall/js"
	"time"
)

// Upstream's scalar build runs without SIMD and includes the network.
// Each request uses a fresh worker so engine history never crosses games.
//
//go:embed browser/marcher-scalar.js
var glue string

//go:embed browser/marcher-scalar.wasm
var wasm []byte

const workerCode = `
onmessage = async ({data}) => {
 try {
  const module = await WebAssembly.compile(data.binary);
  const m = await createMarcher({instantiateWasm(imports, ready) {
    ready(new WebAssembly.Instance(module, imports));
  }});
  const bits = data.bits.map(BigInt);
  postMessage(m._wasm_search(...bits, data.player, data.ms/1000, data.depth, data.chain));
 } catch (e) { console.error(e); postMessage(-1); }
};`

func marcher(bits [4]uint64, player, chain, depth, ms int) int {
	global := js.Global()
	blob := global.Get("Blob").New([]any{glue, "\n", workerCode}, map[string]any{"type": "text/javascript"})
	urls := global.Get("URL")
	url := urls.Call("createObjectURL", blob)
	defer urls.Call("revokeObjectURL", url)
	worker := global.Get("Worker").New(url)
	done := make(chan int, 1)
	callback := js.FuncOf(func(_ js.Value, args []js.Value) any {
		v := args[0].Get("data")
		if v.Type() == js.TypeObject {
			return nil
		} // iteration progress
		packed := -1
		if v.Type() == js.TypeNumber {
			packed = v.Int()
		}
		select {
		case done <- packed:
		default:
		}
		return nil
	})
	defer callback.Release()
	defer worker.Call("terminate")
	worker.Set("onmessage", callback)
	worker.Set("onerror", callback)
	bin := global.Get("Uint8Array").New(len(wasm))
	js.CopyBytesToJS(bin, wasm)
	words := make([]any, 4)
	for i, v := range bits {
		words[i] = strconv.FormatUint(v, 10)
	}
	worker.Call("postMessage", map[string]any{"binary": bin, "bits": words, "depth": depth, "player": player, "chain": chain, "ms": ms})
	select {
	case move := <-done:
		return move
	case <-time.After(8 * time.Second):
		return -1
	}
}
