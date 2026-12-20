//go:build !linux

package core

// listeningPortSet stores local listening ports as compact bitmaps (stubbed on non-Linux).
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
	return nil
}
