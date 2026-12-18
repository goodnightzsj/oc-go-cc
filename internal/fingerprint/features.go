package fingerprint

import (
	"math"
	"regexp"
	"strconv"
)

// Ports of shared/fingerprint-core.js and the shared-detector helpers. The
// numbers must match the upstream detector to the bit the calibration was
// fitted on: all arithmetic is float64, the same order of operations.

const (
	valueMin         = 1
	valueMax         = 355
	dimension        = valueMax - valueMin + 1 // 355
	alpha            = 0.5
	positionalBlocks = 4
	positionalBins   = 16
)

var (
	positionalWeights = []float64{0.6, 0.15, 0.125, 0.125}
	centres           = func() []float64 {
		out := make([]float64, 24)
		for i := range out {
			out[i] = 1 + float64(i)*354/23
		}
		return out
	}()
	lags = []int{1, 2, 3, 5, 8, 13, 21, 34}
)

// ParseNumbers extracts the longest run of valid integers (1..355) from a
// reply. A letter ends a run, but out-of-range numbers do not: an invalid
// number is merely skipped, matching the upstream regex loop.
func ParseNumbers(text string) []int {
	re := regexp.MustCompile(`\d+`)
	matches := re.FindAllStringIndex(text, -1)
	var runs [][]int
	var current []int
	prevEnd := 0
	for _, m := range matches {
		sep := text[prevEnd:m[0]]
		if len(current) > 0 && hasLetter(sep) {
			runs = append(runs, current)
			current = nil
		}
		if v, err := strconv.Atoi(text[m[0]:m[1]]); err == nil && v >= valueMin && v <= valueMax {
			current = append(current, v)
		}
		prevEnd = m[1]
	}
	if len(current) > 0 {
		runs = append(runs, current)
	}
	if len(runs) == 0 {
		return nil
	}
	best := runs[0]
	for _, r := range runs[1:] {
		if len(r) > len(best) {
			best = r
		}
	}
	return best
}

func hasLetter(s string) bool {
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= 0xC0 && r <= 0x24F) || (r >= 0x370 && r <= 0x3FF) || (r >= 0x400 && r <= 0x4FF) ||
			(r >= 0x4E00 && r <= 0x9FFF) || (r >= 0x3040 && r <= 0x30FF) || (r >= 0xAC00 && r <= 0xD7AF) {
			return true
		}
	}
	return false
}

// RequestedNumbers truncates a parsed run to the challenge's requested count.
func RequestedNumbers(numbers []int, expected int) []int {
	if expected > 0 && len(numbers) > expected {
		return numbers[:expected]
	}
	return numbers
}

func countNumbers(numbers []int) []float64 {
	counts := make([]float64, dimension)
	for _, n := range numbers {
		counts[n-valueMin]++
	}
	return counts
}

// hellingerFeature is sqrt((count+alpha)/(total+alpha*355)).
func hellingerFeature(counts []float64) []float64 {
	total := 0.0
	for _, c := range counts {
		total += c
	}
	total += alpha * dimension
	out := make([]float64, len(counts))
	for i, c := range counts {
		out[i] = math.Sqrt((c + alpha) / total)
	}
	return out
}

func splitIntoFour(values []int) [][]int {
	base, rem := len(values)/4, len(values)%4
	chunks := make([][]int, 4)
	start := 0
	for i := 0; i < 4; i++ {
		size := base
		if i < rem {
			size++
		}
		chunks[i] = values[start : start+size]
		start += size
	}
	return chunks
}

// orderedBlockFeature: 4 blocks x 16 bins (16-bin assignment of 1..355) plus
// the last-digit histogram, each smoothed with 0.5 and square-rooted (74 dims).
func orderedBlockFeature(numbers []int) []float64 {
	out := make([]float64, 0, positionalBlocks*positionalBins+10)
	for _, chunk := range splitIntoFour(numbers) {
		bins := make([]float64, positionalBins)
		for i := range bins {
			bins[i] = 0.5
		}
		for _, v := range chunk {
			idx := int(float64(v-1) / 355 * 16)
			if idx > 15 {
				idx = 15
			}
			if idx < 0 {
				idx = 0
			}
			bins[idx]++
		}
		total := 0.0
		for _, b := range bins {
			total += b
		}
		for _, b := range bins {
			out = append(out, math.Sqrt(b/total))
		}
	}
	digits := make([]float64, 10)
	for i := range digits {
		digits[i] = 0.5
	}
	for _, v := range numbers {
		digits[v%10]++
	}
	total := 0.0
	for _, d := range digits {
		total += d
	}
	for _, d := range digits {
		out = append(out, math.Sqrt(d/total))
	}
	return out
}

// ── shared-detector helpers ──────────────────────────────────────────────

func dot(a, b []float64) float64 {
	s := 0.0
	for i := range a {
		s += a[i] * b[i]
	}
	return s
}

func mean2(a []float64) float64 {
	s := 0.0
	for _, x := range a {
		s += x
	}
	return s / float64(len(a))
}

func norm(a []float64) []float64 {
	n := math.Max(math.Sqrt(dot(a, a)), 1e-12)
	out := make([]float64, len(a))
	for i, x := range a {
		out[i] = x / n
	}
	return out
}

func z(a []float64) []float64 {
	m := mean2(a)
	v := 0.0
	for _, x := range a {
		v += (x - m) * (x - m)
	}
	s := math.Max(math.Sqrt(v/float64(len(a))), 1e-12)
	out := make([]float64, len(a))
	for i, x := range a {
		out[i] = (x - m) / s
	}
	return out
}

func columnMean(a [][]float64) []float64 {
	out := make([]float64, len(a[0]))
	for i := range out {
		s := 0.0
		for _, r := range a {
			s += r[i]
		}
		out[i] = s / float64(len(a))
	}
	return out
}

func median(a []float64) float64 {
	v := append([]float64(nil), a...)
	sortFloat64s(v)
	i := len(v) / 2
	if len(v)%2 == 1 {
		return v[i]
	}
	return (v[i-1] + v[i]) / 2
}

func sortFloat64s(v []float64) {
	// sort.Float64s but local to keep imports small
	for i := 1; i < len(v); i++ {
		for j := i; j > 0 && v[j] < v[j-1]; j-- {
			v[j], v[j-1] = v[j-1], v[j]
		}
	}
}

func centred(v, mean, scale []float64) []float64 {
	out := make([]float64, len(v))
	for i, x := range v {
		out[i] = (x - mean[i]) / scale[i]
	}
	return out
}

func subtractBasis(v []float64, basis [][]float64) []float64 {
	coeffs := make([]float64, len(basis))
	for j, row := range basis {
		coeffs[j] = dot(v, row)
	}
	out := make([]float64, len(v))
	for i, x := range v {
		s := x
		for j, row := range basis {
			s -= coeffs[j] * row[i]
		}
		out[i] = s
	}
	return out
}

// transform standardizes the two blocks with the fitted head/full params and
// weights them 0.75 / 0.25 before concatenating.
func transform(b [][]float64, p []ParamBlock) []float64 {
	out := make([]float64, 0, len(b[0])+len(b[1]))
	for j, v := range b {
		scaled := make([]float64, len(v))
		for i, x := range v {
			scaled[i] = (x - p[j].Mean[i]) / p[j].Scale[i]
		}
		unit := norm(scaled)
		w := math.Sqrt(0.25)
		if j == 0 {
			w = math.Sqrt(0.75)
		}
		for _, x := range unit {
			out = append(out, x*w)
		}
	}
	return out
}

// nearest returns the mean of the 7 smallest squared distances (clamped at 0)
// between x and the reference vectors.
func nearest(x []float64, refs [][]float64) float64 {
	xx := dot(x, x)
	dists := make([]float64, len(refs))
	for i, r := range refs {
		d := xx + dot(r, r) - 2*dot(x, r)
		if d < 0 {
			d = 0
		}
		dists[i] = d
	}
	sortFloat64s(dists)
	limit := 7
	if len(dists) < limit {
		limit = len(dists)
	}
	return mean2(dists[:limit])
}

func blocksOf(n []int) [][]float64 {
	return [][]float64{hellingerFeature(countNumbers(n)), orderedBlockFeature(n)}
}

// positionalDecision scores both feature blocks through the fitted positional
// head: each block is standardized, normalized and weighted, then multiplied
// by the per-model weight matrix.
func positionalDecision(numbers []int, head Positional) []float64 {
	parts := [][]float64{
		hellingerFeature(countNumbers(numbers)),
		orderedBlockFeature(numbers),
		positionKernel(numbers),
		sequenceFeatures(numbers),
	}
	x := make([]float64, 0, 751)
	for j, block := range parts {
		p := head.Params[j]
		scaled := make([]float64, len(block))
		for i, v := range block {
			scaled[i] = (v - p.Mean[i]) / p.Scale[i]
		}
		length := math.Sqrt(dot(scaled, scaled))
		if length < 1e-12 {
			length = 1e-12
		}
		root := math.Sqrt(positionalWeights[j])
		for _, v := range scaled {
			x = append(x, v/length*root)
		}
	}
	out := make([]float64, len(head.Weights))
	for k, row := range head.Weights {
		out[k] = dot(row, x) + head.Bias[k]
	}
	return out
}

// ── bank baseline term ───────────────────────────────────────────────────

func baseline(b [][]float64, bank BankArtifacts) []float64 {
	h, o := bank.Hellinger, bank.OrderedBlocks
	hUnit := norm(subtractBasis(centred(b[0], h.FeatureMean, h.FeatureScale), h.NuisanceBasis))
	marginal := make([]float64, len(h.Centroids))
	for i, row := range h.Centroids {
		marginal[i] = dot(hUnit, row)
	}
	oCentered := centred(b[1], o.FeatureMean, o.FeatureScale)
	raw := norm(oCentered)
	projected := norm(subtractBasis(oCentered, o.NuisanceBasis))
	templates := make([]float64, len(o.Centroids))
	for i := range o.Centroids {
		best := math.Inf(-1)
		for _, rows := range o.EnvironmentCentroids {
			if v := dot(raw, rows[i]); v > best {
				best = v
			}
		}
		templates[i] = best
	}
	nuisance := make([]float64, len(o.Centroids))
	for i, row := range o.Centroids {
		nuisance[i] = dot(projected, row)
	}
	tz, nz := z(templates), z(nuisance)
	ordered := make([]float64, len(tz))
	for i := range tz {
		ordered[i] = 0.5*tz[i] + 0.5*nz[i]
	}
	ordered = z(ordered)
	mz := z(marginal)
	out := make([]float64, len(mz))
	for i := range mz {
		out[i] = 0.5*mz[i] + 0.5*ordered[i]
	}
	return out
}

// ── base ranking ─────────────────────────────────────────────────────────

// baseRanking is the port of baseRanking(numbers, artifact.ranker): the
// frequency term (LDA head on the first 128 values + nearest-reference term +
// bank baseline) blended with the positional head.
func baseRanking(numbers [][]int, a *Ranker) []float64 {
	n := len(numbers)
	full := make([][][]float64, n)
	ax := make([][]float64, n)
	for i, nums := range numbers {
		full[i] = blocksOf(nums)
		ax[i] = transform(full[i], a.FullParams)
	}
	lda := make([][]float64, n)
	for i, nums := range numbers {
		head := nums
		if len(head) > 128 {
			head = head[:128]
		}
		x := transform(blocksOf(head), a.HeadParams)
		row := make([]float64, len(a.LDAWeights))
		for k, w := range a.LDAWeights {
			row[k] = dot(w, x) + a.LDABias[k]
		}
		lda[i] = z(row)
	}
	l := z(columnMean(lda))
	// nearest-reference term: per model median over runs of -nearest(x, ref),
	// where each model's references are its 36 stored per-environment vectors.
	nearRaw := make([]float64, len(a.References))
	for m, ref := range a.References {
		vals := make([]float64, n)
		for i := range ax {
			vals[i] = -nearest(ax[i], ref)
		}
		nearRaw[m] = median(vals)
	}
	near := z(nearRaw)

	bankOut := make([][]float64, n)
	for i := range full {
		bankOut[i] = baseline(full[i], a.Bank)
	}
	base := z(columnMean(bankOut))
	freqCombined := make([]float64, len(l))
	for i := range l {
		freqCombined[i] = 0.5*l[i] + 0.25*near[i] + 0.25*base[i]
	}
	frequency := z(freqCombined)

	posRows := make([][]float64, n)
	for i, nums := range numbers {
		posRows[i] = z(positionalDecision(nums, a.Positional))
	}
	positional := z(columnMean(posRows))
	ranking := make([]float64, len(frequency))
	for i := range frequency {
		ranking[i] = a.Blend.Frequency*frequency[i] + a.Blend.Positional*positional[i]
	}
	return ranking
}

// ── sequence shape (program-generated reply guard) ───────────────────────

const (
	seqAutocorrelationLimit = -0.23
	seqSmallStepShareLimit  = 0.05
	seqNearbyPairLimit      = 0.07
	seqRerankNearbyLimit    = 0.08
)

func nearbyPairShare(numbers []int) float64 {
	close, pairs := 0, 0
	for lag := 1; lag <= 3; lag++ {
		for i := lag; i < len(numbers); i++ {
			if absInt(numbers[i]-numbers[i-lag]) <= 20 {
				close++
			}
			pairs++
		}
	}
	return float64(close) / float64(pairs)
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

type SequenceShape struct {
	Autocorrelation float64 `json:"autocorrelation"`
	SmallStepShare  float64 `json:"small_step_share"`
	ModelLike       bool    `json:"model_like"`
}

func sequenceShape(numbers [][]int, hasRerank bool) SequenceShape {
	autos := make([]float64, len(numbers))
	smalls := make([]float64, len(numbers))
	for i, n := range numbers {
		f := make([]float64, len(n))
		for j, v := range n {
			f[j] = float64(v)
		}
		m := mean2(f)
		variance := 0.0
		for _, v := range f {
			variance += (v - m) * (v - m)
		}
		variance /= float64(len(f))
		auto := 1.0
		if variance != 0 {
			s := 0.0
			for j := 0; j+1 < len(f); j++ {
				s += (f[j+1] - m) * (f[j] - m)
			}
			auto = s / float64(len(f)-1) / variance
		}
		autos[i] = auto
		small := 0.0
		for j := 0; j+1 < len(f); j++ {
			if math.Abs(f[j+1]-f[j]) <= 20 {
				small++
			}
		}
		smalls[i] = small / float64(len(f)-1)
	}
	autocorr := median(autos)
	smallShare := median(smalls)
	near := make([]float64, len(numbers))
	for i, n := range numbers {
		near[i] = nearbyPairShare(n)
	}
	limit := seqNearbyPairLimit
	if hasRerank {
		limit = seqRerankNearbyLimit
	}
	return SequenceShape{
		Autocorrelation: autocorr,
		SmallStepShare:  smallShare,
		ModelLike:       autocorr <= seqAutocorrelationLimit || smallShare <= seqSmallStepShareLimit || median(near) <= limit,
	}
}

// ── positional feature blocks ────────────────────────────────────────────

// positionKernel: 24 Gaussian kernels over the value + 10 last-digit one-hots,
// each projected on the first three Legendre polynomials of position (102 dims).
func positionKernel(x []int) []float64 {
	out := make([]float64, 34*3)
	n := float64(len(x))
	for pos, value := range x {
		t := (float64(pos)+0.5)*2/n - 1
		basis := [3]float64{t, 0.5 * (3*t*t - 1), 0.5 * (5*t*t*t - 3*t)}
		weights := make([]float64, 34)
		for k, c := range centres {
			weights[k] = math.Exp(-0.5 * math.Pow((float64(value)-c)/20, 2))
		}
		weights[24+value%10] = 1
		for k, w := range weights {
			for j, b := range basis {
				out[k*3+j] += w * b / n
			}
		}
	}
	return out
}

func centredTransitions(symbols []int, bins int) []float64 {
	joint := make([]float64, bins*bins)
	for i := range joint {
		joint[i] = 0.5
	}
	total := float64(len(symbols)-1) + 0.5*float64(bins*bins)
	for i := 1; i < len(symbols); i++ {
		joint[symbols[i-1]*bins+symbols[i]]++
	}
	for i := range joint {
		joint[i] /= total
	}
	rows := make([]float64, bins)
	for a := 0; a < bins; a++ {
		s := 0.0
		for b := 0; b < bins; b++ {
			s += joint[a*bins+b]
		}
		rows[a] = s
	}
	cols := make([]float64, bins)
	for b := 0; b < bins; b++ {
		s := 0.0
		for a := 0; a < bins; a++ {
			s += joint[a*bins+b]
		}
		cols[b] = s
	}
	out := make([]float64, len(joint))
	for i, v := range joint {
		out[i] = v - rows[i/bins]*cols[i%bins]
	}
	return out
}

func fraction(n int, test func(i int) bool) float64 {
	if n <= 0 {
		return 0
	}
	hits := 0
	for i := 0; i < n; i++ {
		if test(i) {
			hits++
		}
	}
	return float64(hits) / float64(n)
}

// sequenceFeatures: lagged correlations and step statistics (220 dims).
func sequenceFeatures(x []int) []float64 {
	n := len(x)
	f := make([]float64, n)
	for i, v := range x {
		f[i] = float64(v)
	}
	m := mean2(f)
	variance := 0.0
	for _, v := range f {
		variance += (v - m) * (v - m)
	}
	sd := math.Max(math.Sqrt(variance/float64(n)), 1)
	s := make([]float64, n)
	for i, v := range f {
		s[i] = (v - m) / sd
	}
	out := make([]float64, 0, 220)
	for _, lag := range lags {
		count := n - lag
		if count <= 0 {
			continue
		}
		d := make([]float64, count)
		for i := 0; i < count; i++ {
			d[i] = f[i+lag] - f[i]
		}
		corr := 0.0
		for i := 0; i < count; i++ {
			corr += s[i+lag] * s[i]
		}
		out = append(out, corr/float64(count))
		sumAbs := 0.0
		for _, v := range d {
			sumAbs += math.Abs(v)
		}
		out = append(out, sumAbs/float64(count)/355)
		out = append(out, fraction(count, func(i int) bool { return d[i] > 0 }))
		out = append(out, fraction(count, func(i int) bool { return d[i] == 0 }))
		out = append(out, fraction(count, func(i int) bool { return math.Abs(d[i]) <= 5 }))
		out = append(out, fraction(count, func(i int) bool { return math.Abs(d[i]) <= 20 }))
	}
	bin8 := make([]int, n)
	bin16 := make([]int, n)
	digits := make([]int, n)
	for i, v := range x {
		bin8[i] = minInt(7, (v-1)*8/355)
		bin16[i] = minInt(15, (v-1)*16/355)
		digits[i] = v % 10
	}
	out = append(out, centredTransitions(bin8, 8)...)
	out = append(out, centredTransitions(digits, 10)...)
	difference := make([]float64, n-1)
	zStep := make([]float64, n-1)
	for i := 0; i+1 < n; i++ {
		difference[i] = f[i+1] - f[i]
		zStep[i] = math.Abs(s[i+1] - s[i])
	}
	sign := func(v float64) int {
		switch {
		case v > 0:
			return 1
		case v < 0:
			return -1
		}
		return 0
	}
	out = append(out, fraction(n-2, func(i int) bool { return sign(difference[i+1]) == sign(difference[i]) }))
	out = append(out, fraction(n-2, func(i int) bool { return difference[i+1] == difference[i] }))
	out = append(out, fraction(n-1, func(i int) bool { return x[i]%10 == x[i+1]%10 }))
	out = append(out, fraction(n-1, func(i int) bool { return zStep[i] > 1 }))
	out = append(out, fraction(n-1, func(i int) bool { return zStep[i] > 2 }))
	for _, width := range []int{4, 8, 16} {
		sum := 0.0
		for i := 0; i+width <= n; i++ {
			seen := map[int]bool{}
			for j := i; j < i+width; j++ {
				seen[bin16[j]] = true
			}
			sum += float64(len(seen)) / float64(width)
		}
		if n-width+1 > 0 {
			out = append(out, sum/float64(n-width+1))
		}
	}
	return out
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
