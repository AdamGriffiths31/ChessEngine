package main

import (
	"encoding/gob"
	"errors"
	"fmt"
	"os"
)

type checkpoint struct {
	Epoch     int
	Step      int
	Positions int
	Hidden    int
	Params    [][]float32
	AdamM     [][]float32
	AdamV     [][]float32
}

func (c *checkpoint) save(path string) error {
	tmp := path + ".tmp"
	f, err := os.Create(tmp) //nolint:gosec // tmp is the checkpoint path plus a .tmp suffix
	if err != nil {
		return err
	}
	if err := gob.NewEncoder(f).Encode(c); err != nil {
		return errors.Join(err, f.Close())
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func loadCheckpoint(path string) (cp *checkpoint, err error) {
	f, err := os.Open(path) //nolint:gosec // path is the checkpoint file the user named
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	var c checkpoint
	if err = gob.NewDecoder(f).Decode(&c); err != nil {
		return nil, fmt.Errorf("reading checkpoint %s: %w", path, err)
	}
	return &c, nil
}

func newCheckpoint(epoch, step, positions int, m, adamM, adamV *model) checkpoint {
	params, moments, velocities := m.params(), adamM.params(), adamV.params()
	return checkpoint{Epoch: epoch, Step: step, Positions: positions, Hidden: hidden,
		Params: params[:], AdamM: moments[:], AdamV: velocities[:]}
}

func (c *checkpoint) restore(positions int, m, adamM, adamV *model) error {
	if c.Positions != positions || c.Hidden != hidden {
		return fmt.Errorf("checkpoint was made from %d positions with %d hidden units; this run has %d and %d",
			c.Positions, c.Hidden, positions, hidden)
	}
	for _, pair := range []struct {
		dst *model
		src [][]float32
	}{{m, c.Params}, {adamM, c.AdamM}, {adamV, c.AdamV}} {
		dst := pair.dst.params()
		if len(pair.src) != len(dst) {
			return fmt.Errorf("checkpoint has %d parameter groups, want %d", len(pair.src), len(dst))
		}
		for k := range dst {
			if len(pair.src[k]) != len(dst[k]) {
				return fmt.Errorf("checkpoint parameter group %d has %d values, want %d", k, len(pair.src[k]), len(dst[k]))
			}
			copy(dst[k], pair.src[k])
		}
	}
	return nil
}
