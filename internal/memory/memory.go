package memory

import (
	"github.com/joaooliveira247/SysInfo/internal/utils"
	"github.com/shirou/gopsutil/v4/mem"
)

type Memory struct {
	Total      float32 `json:"total"`
	Usage      float32 `json:"usage"`
	Available  float32 `json:"available"`
	Percentage float64 `json:"percentage"`
}

func Collect() (*Memory, error) {
	v, err := mem.VirtualMemory()

	if err != nil {
		return nil, err
	}

	return &Memory{
		Total:      utils.ByteToGygabite(v.Total),
		Usage:      utils.ByteToGygabite(v.Used),
		Available:  utils.ByteToGygabite(v.Available),
		Percentage: v.UsedPercent,
	}, nil
}
