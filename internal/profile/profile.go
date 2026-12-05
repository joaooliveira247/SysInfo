package profile

import (
	"fmt"
	"os/user"
	"strings"
	"sync"
	"time"

	"github.com/shirou/gopsutil/host"
)

type Profile struct {
	Uptime          uint64 `json:"uptime"`
	UptimeFormatted string `json:"uptimeFormatted"`
	BootTime        string `json:"bootTime"`
	HomeDir         string `json:"homeDir"`
	Username        string `json:"username"`
	Name            string `json:"name"`
}

var (
	cachedBootTime string
	cachedHomeDir  string
	cachedUsername string
	cachedName     string
	initErr        error
	once           sync.Once
)

func initStatic() {
	once.Do(func() {
		bootUnix, err := host.BootTime()
		if err != nil {
			initErr = fmt.Errorf("failed to get boot time: %w", err)
			return
		}
		cachedBootTime = time.Unix(int64(bootUnix), 0).Format(time.RFC3339)

		u, err := user.Current()
		if err != nil {
			initErr = fmt.Errorf("failed to get current user: %w", err)
			return
		}

		cachedHomeDir = u.HomeDir
		cachedUsername = u.Username

		// Limpa vírgulas do campo GECOS do Linux (ex: "João,,," -> "João")
		cleanName := strings.TrimSpace(strings.Split(u.Name, ",")[0])
		if cleanName == "" {
			cleanName = u.Username
		}
		cachedName = cleanName
	})
}

func formatUptime(seconds uint64) string {
	days := seconds / 86400
	hours := (seconds % 86400) / 3600
	minutes := (seconds % 3600) / 60

	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	return fmt.Sprintf("%dm", minutes)
}

func Collect() (*Profile, error) {
	initStatic()
	if initErr != nil {
		return nil, initErr
	}

	uptime, err := host.Uptime()
	if err != nil {
		return nil, fmt.Errorf("failed to get uptime: %w", err)
	}

	return &Profile{
		Uptime:          uptime,
		UptimeFormatted: formatUptime(uptime),
		BootTime:        cachedBootTime,
		HomeDir:         cachedHomeDir,
		Username:        cachedUsername,
		Name:            cachedName,
	}, nil
}
