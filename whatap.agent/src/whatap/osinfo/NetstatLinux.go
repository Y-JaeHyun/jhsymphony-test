package osinfo

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// TCP state IDs in /proc/net/tcp (hex values).
var tcpStateNames = map[string]string{
	"01": "Established",
	"02": "SynSent",
	"03": "SynRecv",
	"04": "FinWait1",
	"05": "FinWait2",
	"06": "TimeWait",
	"07": "Close",
	"08": "CloseWait",
	"09": "LastAck",
	"0A": "Listen",
	"0B": "Closing",
}

// ParseNetstat reads /proc/net/tcp (and tcp6) and populates NetstatStat.
func ParseNetstat(stat *NetstatStat) error {
	if err := parseTCPFile("/proc/net/tcp", stat); err != nil {
		return err
	}
	// best-effort for IPv6
	_ = parseTCPFile("/proc/net/tcp6", stat)
	if err := parseFileDescriptors(stat); err != nil {
		return err
	}
	return nil
}

func parseTCPFile(path string, stat *NetstatStat) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	first := true
	for scanner.Scan() {
		if first {
			first = false
			continue // skip header line
		}
		fields := strings.Fields(scanner.Text())
		if len(fields) < 4 {
			continue
		}
		stateHex := strings.ToUpper(fields[3])
		switch stateHex {
		case "01":
			stat.Established++
		case "02":
			stat.SynSent++
		case "03":
			stat.SynRecv++
		case "04":
			stat.FinWait1++
		case "05":
			stat.FinWait2++
		case "06":
			stat.TimeWait++
		case "07":
			stat.Close++
		case "08":
			stat.CloseWait++
		case "09":
			stat.LastAck++
		case "0A":
			stat.Listen++
		case "0B":
			stat.Closing++
		}
	}
	return scanner.Err()
}

// parseFileDescriptors reads /proc/sys/fs/file-nr to get system-wide open fd count.
func parseFileDescriptors(stat *NetstatStat) error {
	f, err := os.Open("/proc/sys/fs/file-nr")
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	if scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) >= 1 {
			v, err := strconv.ParseInt(fields[0], 10, 64)
			if err != nil {
				return fmt.Errorf("parse file-nr: %w", err)
			}
			stat.FileDescriptors = v
		}
	}
	return scanner.Err()
}
