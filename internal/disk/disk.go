package disk

import (
	"encoding/json"
	"os/exec"
	"strings"

	"github.com/joaooliveira247/SysInfo/internal/utils"
	gopsutilDisk "github.com/shirou/gopsutil/v4/disk"
)

type Disk struct {
	Device     string  `json:"device"`
	Mountpoint string  `json:"mountpoint"`
	Model      string  `json:"model"`
	Vendor     string  `json:"vendor"`
	Total      float32 `json:"total"`
	Usage      float32 `json:"usage"`
	Percentage float32 `json:"percentage"`
}

type lsblkInfo struct {
	Model  string
	Vendor string
}

type lsblkOutput struct {
	BlockDevices []lsblkDevice `json:"blockdevices"`
}

type lsblkDevice struct {
	Model       string        `json:"model"`
	Vendor      string        `json:"vendor"`
	Mountpoint  string        `json:"mountpoint"`
	Mountpoints []string      `json:"mountpoints"`
	Children    []lsblkDevice `json:"children"`
}

func Collect() ([]Disk, error) {
	parts, err := gopsutilDisk.Partitions(false)
	if err != nil {
		return nil, err
	}

	lsblkMap := fetchLsblkByMount()

	var list []Disk
	for _, p := range parts {
		if p.Mountpoint != "/" &&
			!strings.HasPrefix(p.Mountpoint, "/run/media/") &&
			!strings.HasPrefix(p.Mountpoint, "/media/") &&
			!strings.HasPrefix(p.Mountpoint, "/mnt/") {
			continue
		}

		u, err := gopsutilDisk.Usage(p.Mountpoint)
		if err != nil {
			continue
		}

		extra := lsblkMap[p.Mountpoint]

		list = append(list, Disk{
			Device:     p.Device,
			Mountpoint: p.Mountpoint,
			Model:      extra.Model,
			Vendor:     extra.Vendor,
			Total:      utils.ByteToGygabite(u.Total),
			Usage:      utils.ByteToGygabite(u.Used),
			Percentage: float32(u.UsedPercent),
		})
	}

	return list, nil
}

func fetchLsblkByMount() map[string]lsblkInfo {
	out, err := exec.Command(
		"lsblk", "-J", "-o", "NAME,MODEL,VENDOR,MOUNTPOINT,MOUNTPOINTS",
	).Output()
	if err != nil {
		return map[string]lsblkInfo{}
	}

	var parsed lsblkOutput
	if err := json.Unmarshal(out, &parsed); err != nil {
		return map[string]lsblkInfo{}
	}

	byMount := make(map[string]lsblkInfo)
	var walk func(devs []lsblkDevice, parentModel, parentVendor string)

	walk = func(devs []lsblkDevice, parentModel, parentVendor string) {
		for _, d := range devs {
			model := strings.TrimSpace(d.Model)
			if model == "" {
				model = parentModel
			}

			vendor := strings.TrimSpace(d.Vendor)
			if vendor == "" {
				vendor = parentVendor
			}

			mounts := append([]string{}, d.Mountpoints...)
			if d.Mountpoint != "" {
				mounts = append(mounts, d.Mountpoint)
			}

			for _, mp := range mounts {
				if mp == "" {
					continue
				}
				if _, exists := byMount[mp]; !exists {
					byMount[mp] = lsblkInfo{
						Model:  model,
						Vendor: vendor,
					}
				}
			}

			if len(d.Children) > 0 {
				walk(d.Children, model, vendor)
			}
		}
	}

	walk(parsed.BlockDevices, "", "")
	return byMount
}
