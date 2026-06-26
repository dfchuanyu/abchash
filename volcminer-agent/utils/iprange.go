package utils

import (
	"fmt"
	"net"
	"strconv"
	"strings"
)

func ipToUint32(ip net.IP) uint32 {
	ip = ip.To4()
	if ip == nil {
		return 0
	}
	return uint32(ip[0])<<24 | uint32(ip[1])<<16 | uint32(ip[2])<<8 | uint32(ip[3])
}

func uint32ToIP(n uint32) string {
	return fmt.Sprintf("%d.%d.%d.%d", n>>24&0xFF, n>>16&0xFF, n>>8&0xFF, n&0xFF)
}

// ExpandIPRange expands a begin-end IP pair into a list of all IPs in the range (inclusive).
func ExpandIPRange(beginIP, endIP string) []string {
	begin := net.ParseIP(beginIP)
	end := net.ParseIP(endIP)
	if begin == nil || end == nil {
		return nil
	}

	beginN := ipToUint32(begin)
	endN := ipToUint32(end)
	if endN < beginN {
		beginN, endN = endN, beginN
	}

	ips := make([]string, 0, endN-beginN+1)
	for n := beginN; n <= endN; n++ {
		ips = append(ips, uint32ToIP(n))
	}
	return ips
}

// ParseIPList parses semicolon-separated IP specs.
// Each spec can be: single IP, CIDR range "192.168.1.1-10", or begin-end pair.
func ParseIPList(input string) []string {
	var result []string
	parts := strings.Split(input, ";")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if strings.Contains(part, "-") {
			result = append(result, parseRangeSpec(part)...)
		} else {
			result = append(result, part)
		}
	}
	return result
}

func parseRangeSpec(spec string) []string {
	idx := strings.LastIndex(spec, "-")
	if idx < 0 {
		return []string{spec}
	}

	prefix := spec[:idx]
	suffix := spec[idx+1:]

	endOctet, err := strconv.Atoi(suffix)
	if err != nil {
		return ExpandIPRange(prefix, suffix)
	}

	lastDot := strings.LastIndex(prefix, ".")
	if lastDot < 0 {
		return []string{spec}
	}

	base := prefix[:lastDot+1]
	startOctet, err := strconv.Atoi(prefix[lastDot+1:])
	if err != nil {
		return []string{spec}
	}

	var ips []string
	for i := startOctet; i <= endOctet; i++ {
		ips = append(ips, fmt.Sprintf("%s%d", base, i))
	}
	return ips
}
