//go:build linux

package core

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

const udpEphemeralMinPort = 32768

// listeningPortSet stores local listening ports as compact bitmaps (16 KiB total, zero GC pointers).
type listeningPortSet struct {
	tcp [1024]uint64
	udp [1024]uint64
}

func (s *listeningPortSet) set(proto string, port uint16) {
	if s == nil {
		return
	}
	idx, bit := port>>6, uint64(1)<<(port&63)
	switch proto {
	case "tcp":
		s.tcp[idx] |= bit
	case "udp":
		s.udp[idx] |= bit
	}
}

func (s *listeningPortSet) contains(proto string, port uint16) bool {
	if s == nil {
		return false
	}
	idx, bit := port>>6, uint64(1)<<(port&63)
	switch proto {
	case "tcp":
		return (s.tcp[idx] & bit) != 0
	case "udp":
		return (s.udp[idx] & bit) != 0
	default:
		return false
	}
}

func readListeningPorts() *listeningPortSet {
	set := &listeningPortSet{}
	parseProcNetFile("/proc/net/tcp", "tcp", "0A", false, set)
	parseProcNetFile("/proc/net/tcp6", "tcp", "0A", false, set)
	// UDP sockets are stateless; state 07 (CLOSE/unconnected) with local port < 32768
	// captures bound service ports while avoiding client ephemeral ports.
	parseProcNetFile("/proc/net/udp", "udp", "07", true, set)
	parseProcNetFile("/proc/net/udp6", "udp", "07", true, set)
	return set
}

func parseProcNetFile(path, proto, wantState string, skipEphemeral bool, out *listeningPortSet) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	// Skip header line.
	if !scanner.Scan() {
		return
	}
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 4 {
			continue
		}
		if fields[3] != wantState {
			continue
		}
		localAddr := fields[1]
		colon := strings.LastIndexByte(localAddr, ':')
		if colon < 0 || colon+1 >= len(localAddr) {
			continue
		}
		p, err := strconv.ParseUint(localAddr[colon+1:], 16, 16)
		if err != nil || p == 0 {
			continue
		}
		if skipEphemeral && p >= udpEphemeralMinPort {
			continue
		}
		out.set(proto, uint16(p))
	}
}
