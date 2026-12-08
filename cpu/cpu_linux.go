package cpu

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const userHZ = 100.0

var stateNames = []string{
	"user", "nice", "system", "idle", "iowait", "irq", "softirq", "steal",
}

type LinuxCollector struct {
	procPath string
	now      func() time.Time
}

func NewLinuxCollector() *LinuxCollector {
	return &LinuxCollector{procPath: "/proc", now: time.Now}
}

var _ CPUCollector = (*LinuxCollector)(nil)

func (c *LinuxCollector) Name() string { return "cpu" }

func (c *LinuxCollector) Collect(ctx context.Context) ([]Metric, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	f, err := os.Open(filepath.Join(c.procPath, "stat"))
	if err != nil {
		return nil, fmt.Errorf("ouverture de stat: %w", err)
	}
	defer f.Close()

	return parseStat(f, c.now())
}

func parseStat(r io.Reader, ts time.Time) ([]Metric, error) {
	var out []Metric

	sc := bufio.NewScanner(r)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())

		if len(fields) == 0 || !strings.HasPrefix(fields[0], "cpu") || fields[0] == "cpu" {
			continue
		}
		core := strings.TrimPrefix(fields[0], "cpu")
		if len(fields) < 1+len(stateNames) {
			return nil, fmt.Errorf("ligne cpu%s trop courte (%d champs)", core, len(fields))
		}

		for i, state := range stateNames {
			ticks, err := strconv.ParseUint(fields[1+i], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("cpu%s champ %s: %w", core, state, err)
			}
			out = append(out, Metric{
				Name:      "system.cpu.time",
				Type:      Counter,
				Unit:      "s",
				Value:     float64(ticks) / userHZ,
				Labels:    map[string]string{"cpu": core, "state": state},
				Timestamp: ts,
			})
		}
	}
	return out, sc.Err()
}
