package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/joaooliveira247/SysInfo/internal/core"
	"github.com/joaooliveira247/SysInfo/internal/disk"
	"github.com/joaooliveira247/SysInfo/internal/memory"
	"github.com/joaooliveira247/SysInfo/internal/profile"
	"github.com/joaooliveira247/SysInfo/internal/system"
)

type Snapshot struct {
	CPU     core.Cpu        `json:"cpu"`
	Memory  memory.Memory   `json:"memory"`
	Disk    []disk.Disk     `json:"disk"`
	System  system.System   `json:"system"`
	Profile profile.Profile `json:"profile"`
	Errors  []string        `json:"errors,omitempty"`
}

func buildSnapshot() (Snapshot, error) {
	var (
		snap Snapshot
		errs []error
	)

	if cpu, err := core.Collect(); err != nil {
		errs = append(errs, err)
	} else {
		snap.CPU = *cpu
	}

	if memory, err := memory.Collect(); err != nil {
		errs = append(errs, err)
	} else {
		snap.Memory = *memory
	}

	if disk, err := disk.Collect(); err != nil {
		errs = append(errs, err)
	} else {
		snap.Disk = disk
	}

	if sys, err := system.Collect(); err != nil {
		errs = append(errs, err)
	} else {
		snap.System = *sys
	}

	if prf, err := profile.Collect(); err != nil {
		errs = append(errs, err)
	} else {
		snap.Profile = *prf
	}

	return snap, nil
}

func main() {
	snap, err := buildSnapshot()

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if encErr := enc.Encode(snap); encErr != nil {
		fmt.Fprintf(os.Stderr, "erro ao codificar JSON: %v\n", encErr)
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}
