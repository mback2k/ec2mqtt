package main

import (
	"fmt"
	"strconv"
	"strings"
)

// ParsedData holds the extracted values.
type ParsedData struct {
	Addr             string
	SecondsTotal     uint32
	SecondsOn        uint32
	ConsumptionTotal uint32
	Power            float64
	PowerMax         float64
	Resets           uint8
	Reception        uint8
}

// parseSerialLine parses a single serial line according to the specified logic.
func parseSerialLine(line string) (*ParsedData, error) {
	if !strings.HasPrefix(line, "OK 22 ") {
		return nil, fmt.Errorf("line does not start with OK 22")
	}
	parts := strings.Fields(line[6:]) // Skip "OK 22 "
	if len(parts) < 20 {
		return nil, fmt.Errorf("not enough bytes")
	}
	bytes := make([]uint8, len(parts))
	for i, p := range parts {
		v, err := strconv.Atoi(p)
		if err != nil {
			return nil, fmt.Errorf("invalid integer %q: %w", p, err)
		}
		bytes[i] = uint8(v)
	}

	addr := fmt.Sprintf("%02X%02X", bytes[0], bytes[1])
	secondsTotal := uint32(bytes[2])<<24 | uint32(bytes[3])<<16 | uint32(bytes[4])<<8 | uint32(bytes[5])
	secondsOn := uint32(bytes[6])<<24 | uint32(bytes[7])<<16 | uint32(bytes[8])<<8 | uint32(bytes[9])
	consumptionTotal := uint32(bytes[10])<<24 | uint32(bytes[11])<<16 | uint32(bytes[12])<<8 | uint32(bytes[13])
	power := float64(uint16(bytes[14])<<8|uint16(bytes[15])) / 10.0
	powerMax := float64(uint16(bytes[16])<<8|uint16(bytes[17])) / 10.0
	resets := bytes[18]
	reception := bytes[19]

	return &ParsedData{
		Addr:             addr,
		SecondsTotal:     secondsTotal,
		SecondsOn:        secondsOn,
		ConsumptionTotal: consumptionTotal,
		Power:            power,
		PowerMax:         powerMax,
		Resets:           resets,
		Reception:        reception,
	}, nil
}
