package main

import (
	"bytes"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/AdamGriffiths31/ChessEngine/internal/nnue"
)

func TestLoad_SkipsCutOffLastLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.txt")
	content := "8/8/8/8/8/8/8/K6k w - - 0 1 | 25 | 0.5\n" +
		"8/8/8/8/8/8/8/K6k b - - 0 1 | -40 | 1.0\n" +
		"8/8/8/8/8/8/8/K6k w - - 0 1 | 12"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	data, err := load(path, 0.3)
	if err != nil {
		t.Fatal(err)
	}
	if data.len() != 2 {
		t.Errorf("loaded %d positions, want the 2 complete lines", data.len())
	}
}

func TestCheckpoint_SaveThenRestoreRoundTrips(t *testing.T) {
	path := filepath.Join(t.TempDir(), "net.ckpt")
	rng := rand.New(rand.NewPCG(1, 2))
	m, adamM, adamV := newModel(rng), newModel(rng), newModel(rng)

	ckpt := checkpoint{Epoch: 4, Step: 99, Positions: 1000, Hidden: hidden,
		Params: m.params(), AdamM: adamM.params(), AdamV: adamV.params()}
	if err := ckpt.save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadCheckpoint(path)
	if err != nil {
		t.Fatal(err)
	}

	restored, restoredM, restoredV := newLike(m), newLike(m), newLike(m)
	if err := loaded.restore(1000, restored, restoredM, restoredV); err != nil {
		t.Fatal(err)
	}
	if loaded.Epoch != 4 || loaded.Step != 99 {
		t.Errorf("epoch, step = %d, %d; want 4, 99", loaded.Epoch, loaded.Step)
	}
	if restored.ftWeights[123] != m.ftWeights[123] || restoredV.outBias[0] != adamV.outBias[0] {
		t.Error("restored weights differ from the saved ones")
	}
}

func TestRun_PrintsFloatModelLabelErrorOnValidation(t *testing.T) {
	dir := t.TempDir()
	dataPath := filepath.Join(dir, "data.txt")
	placements := []string{
		"rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR",
		"r1bqkbnr/pppp1ppp/2n5/4p3/4P3/5N2/PPPP1PPP/RNBQKB1R",
		"8/5k2/8/3P4/8/8/5K2/8",
		"4k3/8/8/8/8/8/4P3/4K2R",
	}
	var lines strings.Builder
	for i := range 400 {
		side := "w"
		if i%2 == 1 {
			side = "b"
		}
		fmt.Fprintf(&lines, "%s %s - - 0 1 | %d | %.1f\n", placements[i%len(placements)], side, i*37%1200-600, float64(i%3)/2)
	}
	if err := os.WriteFile(dataPath, []byte(lines.String()), 0o600); err != nil {
		t.Fatal(err)
	}

	opts := options{data: dataPath, out: filepath.Join(dir, "net.nnue"), epochs: 1, batch: 64,
		lr: 0.001, wdl: 0.3, threads: 2, validFrac: 0.25, checkpoint: filepath.Join(dir, "net.ckpt")}
	var out bytes.Buffer
	if err := run(opts, &out); err != nil {
		t.Fatal(err)
	}
	match := regexp.MustCompile(`float-model label error ([0-9.]+) cp \(([0-9.]+) cp within 300\)`).FindStringSubmatch(out.String())
	if match == nil {
		t.Fatalf("no label error line in output:\n%s", out.String())
	}
	printed, err := strconv.ParseFloat(match[1], 64)
	if err != nil || math.IsInf(printed, 0) || math.IsNaN(printed) {
		t.Fatalf("printed label error %q is not a finite number", match[1])
	}
	printedNear, err := strconv.ParseFloat(match[2], 64)
	if err != nil || math.IsInf(printedNear, 0) || math.IsNaN(printedNear) {
		t.Fatalf("printed near-level label error %q is not a finite number", match[2])
	}

	ckpt, err := loadCheckpoint(opts.checkpoint)
	if err != nil {
		t.Fatal(err)
	}
	data, err := load(dataPath, opts.wdl)
	if err != nil {
		t.Fatal(err)
	}
	m := newModel(rand.New(rand.NewPCG(1, 2)))
	if err := ckpt.restore(data.len(), m, newLike(m), newLike(m)); err != nil {
		t.Fatal(err)
	}
	valid := shuffledIndexes(data.len(), rand.New(rand.NewPCG(1, 2)))[:int(float64(data.len())*opts.validFrac)]
	var a activations
	var sum, nearSum float64
	nearN := 0
	for _, i := range valid {
		record := data.records.At(int(i))
		label := float64(record.Score())
		if record.BlackToMove() {
			label = -label
		}
		cp := float64(m.forward(record.AppendFeatures(nil), record.BlackToMove(), &a)) * nnue.Scale
		sum += math.Abs(cp - label)
		if math.Abs(label) < 300 {
			nearSum += math.Abs(cp - label)
			nearN++
		}
	}
	if nearN == 0 || nearN == len(valid) {
		t.Fatalf("fixture has %d of %d validation labels within 300cp; want some on each side", nearN, len(valid))
	}
	if wantNear := nearSum / float64(nearN); math.Abs(printedNear-wantNear) > 0.05 {
		t.Errorf("printed near-level label error %.1f cp, direct computation gives %.3f cp", printedNear, wantNear)
	}
	want := sum / float64(len(valid))
	if math.Abs(printed-want) > 0.05 {
		t.Errorf("printed label error %.1f cp, direct computation on the validation rows gives %.3f cp", printed, want)
	}
}
