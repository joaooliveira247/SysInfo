package system

import (
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/shirou/gopsutil/host"
)

type System struct {
	Host   string `json:"host"`
	OS     string `json:"os"`
	Kernel string `json:"kernel"`
}

var (
	cachedSystem System
	initErr      error
	once         sync.Once
)

func readHardwareModel(fallback string) string {
	// Em notebooks Lenovo, o nome comercial fica em product_version e o SKU (ex: 82MG) em product_name
	for _, path := range []string{
		"/sys/devices/virtual/dmi/id/product_version",
		"/sys/devices/virtual/dmi/id/product_name",
	} {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		val := strings.TrimSpace(string(data))
		if val != "" && !strings.EqualFold(val, "None") && !strings.EqualFold(val, "To be filled by O.E.M.") {
			return val
		}
	}
	return fallback
}

func readOSDisplay(info *host.InfoStat) string {
	var prettyName string

	if data, err := os.ReadFile("/etc/os-release"); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if after, ok := strings.CutPrefix(line, "PRETTY_NAME="); ok {
				prettyName = strings.Trim(after, `"'`)
				break
			}
		}
	}

	if prettyName == "" {
		prettyName = info.OS
	}

	// Reaproveita o PlatformVersion do gopsutil (que retornou "Soaring" no seu sistema)
	codename := strings.TrimSpace(info.PlatformVersion)
	if codename != "" && !strings.Contains(strings.ToLower(prettyName), strings.ToLower(codename)) {
		// Capitaliza a primeira letra caso venha em minúsculo ("soaring" -> "Soaring")
		codename = strings.ToUpper(codename[:1]) + codename[1:]
		return fmt.Sprintf("%s, %s", prettyName, codename)
	}

	return prettyName
}

func initStatic() {
	once.Do(func() {
		info, err := host.Info()
		if err != nil {
			initErr = fmt.Errorf("failed to get host info: %w", err)
			return
		}

		cachedSystem = System{
			Host:   readHardwareModel(info.Hostname),
			OS:     readOSDisplay(info),
			Kernel: info.KernelVersion,
		}
	})
}

func Collect() (*System, error) {
	initStatic()
	if initErr != nil {
		return nil, initErr
	}

	res := cachedSystem
	return &res, nil
}
