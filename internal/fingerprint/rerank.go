package fingerprint

import (
	"context"
	_ "embed"
	"encoding/binary"
	"errors"
	"math"
	"sync"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

// rerank.wasm is the shortlist re-ranking kernel from the upstream detector
// (lmfpd, MIT). It takes the top-4 candidates' stored reference groups plus
// the three answers and returns a score adjustment for each candidate. The
// kernel is ~178 KB and stateless apart from its linear memory, so one
// instance is reused; calls are serialized by mu because a caller writes the
// input array into that same memory.
//
//go:embed rerank.wasm
var rerankWasm []byte

type rerankKernel struct {
	mu       sync.Mutex
	runtime  wazero.Runtime
	allocate func(context.Context, uint64) (uint64, error)
	adjust   func(context.Context) (uint64, error)
	memory   api.Memory
}

var (
	rerankOnce sync.Once
	rerankInst *rerankKernel
	rerankErr  error
)

func loadRerankKernel() (*rerankKernel, error) {
	rerankOnce.Do(func() {
		ctx := context.Background()
		rt := wazero.NewRuntime(ctx)
		mod, err := rt.Instantiate(ctx, rerankWasm)
		if err != nil {
			rerankErr = err
			return
		}
		allocFn := mod.ExportedFunction("allocate")
		adjustFn := mod.ExportedFunction("adjust")
		if allocFn == nil || adjustFn == nil {
			rerankErr = errors.New("fingerprint: rerank kernel lacks allocate/adjust")
			return
		}
		rerankInst = &rerankKernel{
			runtime: rt,
			allocate: func(ctx context.Context, size uint64) (uint64, error) {
				res, err := allocFn.Call(ctx, size)
				if err != nil || len(res) != 1 {
					return 0, err
				}
				return res[0], nil
			},
			adjust: func(ctx context.Context) (uint64, error) {
				res, err := adjustFn.Call(ctx)
				if err != nil || len(res) != 1 {
					return 0, err
				}
				return res[0], nil
			},
			memory: mod.Memory(),
		}
	})
	return rerankInst, rerankErr
}

// rerank mirrors the upstream rerank(scores, answers, references): only when
// there are exactly three answers of >=80 values does the shortlist get its
// adjustment; otherwise the base scores pass through unchanged.
func rerank(scores []float64, answers [][]int, references [][]int) ([]float64, error) {
	if len(answers) != 3 {
		return scores, nil
	}
	for _, a := range answers {
		if len(a) < 80 {
			return scores, nil
		}
	}
	kernel, err := loadRerankKernel()
	if err != nil {
		return nil, err
	}
	top := topIndices(scores, 4)
	query := packGroup(answers)
	size := 1
	for _, i := range top {
		size += len(references[i])
	}
	size += len(query)

	buf := make([]byte, size*4)
	pos := 0
	put := func(v int) {
		binary.LittleEndian.PutUint32(buf[pos*4:], uint32(v))
		pos++
	}
	put(len(top))
	for _, i := range top {
		for _, v := range references[i] {
			put(v)
		}
	}
	for _, v := range query {
		put(v)
	}

	ctx := context.Background()
	kernel.mu.Lock()
	defer kernel.mu.Unlock()
	off, err := kernel.allocate(ctx, uint64(size))
	if err != nil {
		return nil, err
	}
	if !kernel.memory.Write(uint32(off), buf) {
		return nil, errors.New("fingerprint: rerank input write failed")
	}
	out, err := kernel.adjust(ctx)
	if err != nil {
		return nil, err
	}
	if out == 0 {
		return nil, errors.New("fingerprint: invalid reference groups for shortlist ranking")
	}
	raw, ok := kernel.memory.Read(uint32(out), uint32(len(top)*8))
	if !ok {
		return nil, errors.New("fingerprint: rerank output out of bounds")
	}
	ranking := append([]float64(nil), scores...)
	for j, i := range top {
		delta := math.Float64frombits(binary.LittleEndian.Uint64(raw[j*8:]))
		ranking[i] += delta
	}
	for _, v := range ranking {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, errors.New("fingerprint: invalid shortlist ranking")
		}
	}
	return ranking, nil
}

func packGroup(answers [][]int) []int {
	out := make([]int, 0)
	for _, a := range answers {
		out = append(out, len(a))
		out = append(out, a...)
	}
	return out
}

// topIndices returns the indices of the n highest scores, ties by lower index
// (matching the JS Array.prototype.sort stability on the ascending map).
func topIndices(scores []float64, n int) []int {
	idx := make([]int, len(scores))
	for i := range idx {
		idx[i] = i
	}
	// insertion sort: deterministic for small arrays; n<=4 needed.
	for i := 1; i < len(idx); i++ {
		for j := i; j > 0; j-- {
			a, b := idx[j-1], idx[j]
			if scores[b] > scores[a] {
				idx[j-1], idx[j] = b, a
			} else {
				break
			}
		}
	}
	if len(idx) < n {
		n = len(idx)
	}
	return idx[:n]
}
