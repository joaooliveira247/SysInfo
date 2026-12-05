package core

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/sensors"
)

type Cpu struct {
	ModelName   string   `json:"modelName"`
	Topology    Topology `json:"topology"`
	Usage       float32  `json:"usage"`
	Temperature float32  `json:"temperature"`
	Cores       []Core   `json:"cores"`
}

type Topology struct {
	Physical int `json:"physical"`
	Logical  int `json:"logical"`
}

type Core struct {
	Usage       []int   `json:"usage"`
	Temperature float32 `json:"temperature"`
}

type coreMapping struct {
	coreID     string
	logicalIDs []int32
}

var (
	cachedModel    string
	cachedTopology Topology
	cachedMappings []coreMapping
	initErr        error
	once           sync.Once
)

func initStatic() {
	once.Do(func() {
		infos, err := cpu.Info()
		if err != nil {
			initErr = fmt.Errorf("failed to get cpu info: %w", err)
			return
		}
		if len(infos) == 0 {
			initErr = errors.New("cpu info not found")
			return
		}

		cachedModel = infos[0].ModelName

		physical, err := cpu.Counts(false)
		if err != nil {
			initErr = fmt.Errorf("failed to get physical cores: %w", err)
			return
		}

		logical, err := cpu.Counts(true)
		if err != nil {
			initErr = fmt.Errorf("failed to get logical cores: %w", err)
			return
		}

		cachedTopology = Topology{
			Physical: physical,
			Logical:  logical,
		}

		// Agrupa as threads lógicas (CPU) pelo núcleo físico (PhysicalID + CoreID)
		groupMap := make(map[string]*coreMapping)
		var keys []string

		for _, info := range infos {
			key := info.PhysicalID + ":" + info.CoreID
			if _, exists := groupMap[key]; !exists {
				groupMap[key] = &coreMapping{
					coreID: info.CoreID,
				}
				keys = append(keys, key)
			}
			groupMap[key].logicalIDs = append(groupMap[key].logicalIDs, info.CPU)
		}

		// Ordena pelo número do CoreID para manter Core 0, Core 1, Core 2, Core 3 em ordem
		sort.Slice(keys, func(i, j int) bool {
			idA, errA := strconv.Atoi(groupMap[keys[i]].coreID)
			idB, errB := strconv.Atoi(groupMap[keys[j]].coreID)
			if errA == nil && errB == nil {
				return idA < idB
			}
			return keys[i] < keys[j]
		})

		cachedMappings = make([]coreMapping, 0, len(keys))
		for _, k := range keys {
			cachedMappings = append(cachedMappings, *groupMap[k])
		}
	})
}

func readTemperatures() (pkgTemp float32, coreTemps map[string]float32) {
	coreTemps = make(map[string]float32)

	temps, err := sensors.TemperaturesWithContext(context.Background())
	if err != nil {
		return 0, coreTemps
	}

	var fallbackTemp float32

	for _, t := range temps {
		key := t.SensorKey
		val := float32(t.Temperature)

		switch {
		case strings.HasPrefix(key, "coretemp_package_id_"):
			if pkgTemp == 0 {
				pkgTemp = val
			}
		case key == "k10temp_tctl" || key == "zenpower_tctl":
			if pkgTemp == 0 {
				pkgTemp = val
			}
		case key == "acpitz":
			fallbackTemp = val
		case strings.HasPrefix(key, "coretemp_core_"):
			coreID := strings.TrimPrefix(key, "coretemp_core_")
			coreTemps[coreID] = val
		}
	}

	if pkgTemp == 0 {
		pkgTemp = fallbackTemp
	}

	return pkgTemp, coreTemps
}

func Collect() (*Cpu, error) {
	initStatic()
	if initErr != nil {
		return nil, initErr
	}

	totalPct, err := cpu.Percent(1*time.Second, false)
	if err != nil {
		return nil, fmt.Errorf("failed to get total cpu usage: %w", err)
	}

	perLogicalPct, err := cpu.Percent(1*time.Second, true)
	if err != nil {
		return nil, fmt.Errorf("failed to get per-core cpu usage: %w", err)
	}

	pkgTemp, coreTemps := readTemperatures()

	var totalUsage float32
	if len(totalPct) > 0 {
		totalUsage = float32(totalPct[0])
	}

	cores := make([]Core, len(cachedMappings))
	for i, m := range cachedMappings {
		usages := make([]int, len(m.logicalIDs))
		for j, cpuIdx := range m.logicalIDs {
			if int(cpuIdx) < len(perLogicalPct) {
				usages[j] = int(math.Round(perLogicalPct[cpuIdx]))
			}
		}

		cores[i] = Core{
			Usage:       usages,
			Temperature: coreTemps[m.coreID], // fica 0 se não houver sensor individual (ex: alguns Ryzen)
		}
	}

	return &Cpu{
		ModelName:   cachedModel,
		Topology:    cachedTopology,
		Usage:       totalUsage,
		Temperature: pkgTemp,
		Cores:       cores,
	}, nil
}
