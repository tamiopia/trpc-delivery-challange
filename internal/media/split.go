package media

import (
	"fmt"
	"math"
	"sort"

	"the-lions-share/internal/domain"
)

const (
	WindowSeconds = 0.02
	MinSilenceSec = 0.25
	AirSeconds    = 0.08
	ClearMargin   = 1.3
)

type interval struct {
	start int
	end   int
}

// Silence represents a pause interval in seconds.
type Silence struct {
	Start float64
	End   float64
}

func quietWindows(samples []int16, rate int) ([]bool, int) {
	size := int(float64(rate) * WindowSeconds)
	if size < 1 {
		size = 1
	}

	numWindows := (len(samples) + size - 1) / size
	levels := make([]float64, 0, numWindows)
	var maxLevel float64

	for start := 0; start < len(samples); start += size {
		end := start + size
		if end > len(samples) {
			end = len(samples)
		}
		chunk := samples[start:end]
		var sumSquares float64
		for _, s := range chunk {
			f := float64(s)
			sumSquares += f * f
		}
		level := math.Sqrt(sumSquares / float64(len(chunk)))
		levels = append(levels, level)
		if level > maxLevel {
			maxLevel = level
		}
	}

	threshold := math.Max(60.0, 0.04*maxLevel)
	quiet := make([]bool, len(levels))
	for i, l := range levels {
		quiet[i] = l < threshold
	}
	return quiet, size
}

func runsOfQuiet(quiet []bool) []interval {
	var runs []interval
	var start = -1
	for i, q := range quiet {
		if q && start == -1 {
			start = i
		} else if !q && start != -1 {
			runs = append(runs, interval{start: start, end: i})
			start = -1
		}
	}
	if start != -1 {
		runs = append(runs, interval{start: start, end: len(quiet)})
	}
	return runs
}

func interiorSilences(quiet []bool, size, rate int) []interval {
	minSamples := int(MinSilenceSec * float64(rate))
	var silences []interval
	for _, r := range runsOfQuiet(quiet) {
		if r.start > 0 && r.end < len(quiet) {
			sampleStart := r.start * size
			sampleEnd := r.end * size
			if (sampleEnd - sampleStart) >= minSamples {
				silences = append(silences, interval{start: sampleStart, end: sampleEnd})
			}
		}
	}
	return silences
}

// FindSilences returns the start and end in seconds of all interior pauses.
func FindSilences(data []byte) ([]Silence, error) {
	samples, rate, err := DecodeWAV(data)
	if err != nil {
		return nil, err
	}
	quiet, size := quietWindows(samples, rate)
	interior := interiorSilences(quiet, size, rate)

	result := make([]Silence, len(interior))
	for i, s := range interior {
		result[i] = Silence{
			Start: float64(s.start) / float64(rate),
			End:   float64(s.end) / float64(rate),
		}
	}
	return result, nil
}

func trimSamples(samples []int16, rate int) []int16 {
	quiet, size := quietWindows(samples, rate)
	var firstLoud = -1
	var lastLoud = -1
	for i, q := range quiet {
		if !q {
			if firstLoud == -1 {
				firstLoud = i
			}
			lastLoud = i
		}
	}
	if firstLoud == -1 {
		return samples
	}

	air := int(AirSeconds * float64(rate))
	start := firstLoud*size - air
	if start < 0 {
		start = 0
	}
	end := (lastLoud+1)*size + air
	if end > len(samples) {
		end = len(samples)
	}
	return samples[start:end]
}

func chooseByLength(silences []interval, needed, rate int) ([]interval, error) {
	ranked := make([]interval, len(silences))
	copy(ranked, silences)
	sort.Slice(ranked, func(i, j int) bool {
		return (ranked[i].end - ranked[i].start) > (ranked[j].end - ranked[j].start)
	})

	if needed > 0 && len(ranked) > needed {
		shortestBreak := ranked[needed-1].end - ranked[needed-1].start
		longestInner := ranked[needed].end - ranked[needed].start
		if float64(shortestBreak) < ClearMargin*float64(longestInner) {
			return nil, &domain.SplitError{
				Message: fmt.Sprintf("ambiguous: the shortest line break (%.2f s) is not clearly longer than a pause inside a line (%.2f s)",
					float64(shortestBreak)/float64(rate), float64(longestInner)/float64(rate)),
			}
		}
	}

	if needed > len(ranked) {
		needed = len(ranked)
	}
	return ranked[:needed], nil
}

func chooseByText(silences []interval, quiet []bool, size int, weights []float64) ([]interval, error) {
	spokenBefore := make([]int, len(quiet)+1)
	for i, q := range quiet {
		add := 1
		if q {
			add = 0
		}
		spokenBefore[i+1] = spokenBefore[i] + add
	}
	totalSpoken := float64(spokenBefore[len(quiet)])
	if totalSpoken == 0 {
		totalSpoken = 1
	}

	sortedSilences := make([]interval, len(silences))
	copy(sortedSilences, silences)
	sort.Slice(sortedSilences, func(i, j int) bool {
		return sortedSilences[i].start < sortedSilences[j].start
	})

	position := make([]float64, len(sortedSilences))
	for i, s := range sortedSilences {
		idx := s.start / size
		if idx > len(quiet) {
			idx = len(quiet)
		}
		position[i] = float64(spokenBefore[idx]) / totalSpoken
	}

	var totalWeight float64
	minWeight := math.MaxFloat64
	for _, w := range weights {
		totalWeight += w
		if w < minWeight {
			minWeight = w
		}
	}

	expected := make([]float64, len(weights)-1)
	var running float64
	for i := 0; i < len(weights)-1; i++ {
		running += weights[i]
		expected[i] = running / totalWeight
	}
	tolerance := 0.5 * minWeight / totalWeight

	count := len(sortedSilences)
	needed := len(expected)
	inf := math.Inf(1)

	// best[j][k]: min distance of placing j breaks using only first k pauses
	best := make([][]float64, needed+1)
	took := make([][]bool, needed+1)
	for j := 0; j <= needed; j++ {
		best[j] = make([]float64, count+1)
		took[j] = make([]bool, count+1)
		for k := 0; k <= count; k++ {
			best[j][k] = inf
		}
	}
	for k := 0; k <= count; k++ {
		best[0][k] = 0.0
	}

	for j := 1; j <= needed; j++ {
		for k := j; k <= count; k++ {
			distance := math.Abs(position[k-1] - expected[j-1])
			use := inf
			if distance <= tolerance {
				use = best[j-1][k-1] + distance
			}
			skip := best[j][k-1]
			if use < skip {
				best[j][k] = use
				took[j][k] = true
			} else {
				best[j][k] = skip
				took[j][k] = false
			}
		}
	}

	if math.IsInf(best[needed][count], 1) {
		return nil, &domain.SplitError{Message: "no pause is close to where the text says a line should end"}
	}

	chosen := make([]interval, 0, needed)
	j, k := needed, count
	for j > 0 {
		if took[j][k] {
			chosen = append(chosen, sortedSilences[k-1])
			j--
		}
		k--
	}
	return chosen, nil
}

// SplitTake cuts a multi-shot narration take into `lines` trimmed WAV clips at pauses.
func SplitTake(data []byte, lines int, weights []float64) ([][]byte, error) {
	samples, rate, err := DecodeWAV(data)
	if err != nil {
		return nil, err
	}
	quiet, size := quietWindows(samples, rate)
	silences := interiorSilences(quiet, size, rate)
	needed := lines - 1

	if weights != nil && len(weights) != lines {
		return nil, &domain.SplitError{Message: fmt.Sprintf("got %d weights for %d lines", len(weights), lines)}
	}
	if len(silences) < needed {
		return nil, &domain.SplitError{Message: fmt.Sprintf("found %d pauses but need %d to separate %d lines", len(silences), needed, lines)}
	}

	var chosen []interval
	if weights == nil {
		chosen, err = chooseByLength(silences, needed, rate)
	} else if needed > 0 {
		chosen, err = chooseByText(silences, quiet, size, weights)
	}
	if err != nil {
		return nil, err
	}

	cuts := make([]int, len(chosen))
	for i, s := range chosen {
		cuts[i] = (s.start + s.end) / 2
	}
	sort.Ints(cuts)

	edges := make([]int, 0, len(cuts)+2)
	edges = append(edges, 0)
	edges = append(edges, cuts...)
	edges = append(edges, len(samples))

	result := make([][]byte, 0, lines)
	for i := 0; i < len(edges)-1; i++ {
		chunk := samples[edges[i]:edges[i+1]]
		trimmed := trimSamples(chunk, rate)
		wavBytes, encodeErr := EncodeWAV(trimmed, rate, 1)
		if encodeErr != nil {
			return nil, encodeErr
		}
		result = append(result, wavBytes)
	}
	return result, nil
}
