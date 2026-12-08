package echonetlite

import (
	"context"
	"encoding/binary"
	"fmt"
	"slices"
	"strings"
)

const (
	EPCOperationStatus                       = 0x80
	epcProtocol                              = 0x82
	EPCInstantaneousElectricPowerConsumption = 0x84
	EPCConsumedCumulativeElectricEnergy      = 0x85
	EPCCurrentLimit                          = 0x87
	EPCFaultStatus                           = 0x88
	EPCFaultDescription                      = 0x89
	epcManufacturer                          = 0x8A
	epcProductCode                           = 0x8C
	EPCPowerSaving                           = 0x8F
	EPCPowerLimit                            = 0x99
	EPCHourMeter                             = 0x9A
)

// SuperClass contains the monitored properties defined by the device object
// superclass. A nil field means the reading has no sample for that property.
type SuperClass struct {
	OperationStatus                       *uint8
	Protocol                              *Protocol
	InstantaneousElectricPowerConsumption *uint16 // W
	ConsumedCumulativeElectricEnergy      *uint32 // 0.001 kWh
	CurrentLimit                          *uint8  // %
	FaultStatus                           *uint8
	FaultDescription                      *uint16
	Manufacturer                          *[3]byte
	ProductCode                           *string
	PowerSaving                           *uint8
	PowerLimit                            *uint16 // W
	HourMeter                             *uint64 // seconds
}

// Protocol is the decoded Standard version information property (EPC 0x82).
// Release and Revision identify the APPENDIX version supported by the device instance.
type Protocol struct {
	Release  byte
	Revision byte
}

func (v Protocol) String() string {
	return fmt.Sprintf("%c.%d", v.Release, v.Revision)
}

func decodeProtocol(edt []byte) (Protocol, error) {
	if len(edt) != 4 {
		return Protocol{}, fmt.Errorf("EPC 0x%02X: expected 4 bytes, got %d", epcProtocol, len(edt))
	}
	release := edt[2]
	if release == 'a' { // Release A uses lowercase in EPC 0x82.
		release = 'A'
	}
	if release < 'A' || release > 'Z' {
		return Protocol{}, fmt.Errorf("EPC 0x%02X: invalid Appendix release %q", epcProtocol, release)
	}
	return Protocol{Release: release, Revision: edt[3]}, nil
}

func decodeProductCode(edt []byte) (string, error) {
	if len(edt) != 12 {
		return "", fmt.Errorf("expected 12 bytes, got %d", len(edt))
	}
	productCode := strings.TrimRight(string(edt), "\x00 ")
	for _, char := range productCode {
		if char < ' ' || char > '~' {
			return "", fmt.Errorf("product code contains a non-printable ASCII character")
		}
	}
	return productCode, nil
}

// superClassEPCs selects the superclass and class-required EPCs still to read.
func superClassEPCs(supported [256]bool, alreadyRead map[uint8][]byte, classRequired ...uint8) (required, optional []uint8) {
	required = append([]uint8{EPCOperationStatus, EPCFaultStatus, epcProtocol, epcManufacturer}, classRequired...)
	required = slices.DeleteFunc(required, func(epc uint8) bool { return len(alreadyRead[epc]) != 0 })
	for _, epc := range []uint8{
		EPCInstantaneousElectricPowerConsumption, EPCConsumedCumulativeElectricEnergy, EPCCurrentLimit,
		EPCFaultDescription, epcProductCode, EPCPowerSaving, EPCPowerLimit, EPCHourMeter,
	} {
		if supported[epc] && len(alreadyRead[epc]) == 0 && !slices.Contains(required, epc) {
			optional = append(optional, epc)
		}
	}
	return required, optional
}

func (r propertyReader) decodeSuperClass(ctx context.Context, values map[uint8][]byte, required []uint8) (SuperClass, error) {
	operationStatus, err := decodeByte(values[EPCOperationStatus], 0x30, 0x31)
	if err != nil {
		return SuperClass{}, fmt.Errorf("EPC 0x%02X: %w", EPCOperationStatus, err)
	}
	faultStatus, err := decodeByte(values[EPCFaultStatus], 0x41, 0x42)
	if err != nil {
		return SuperClass{}, fmt.Errorf("EPC 0x%02X: %w", EPCFaultStatus, err)
	}
	protocol, err := decodeProtocol(values[epcProtocol])
	if err != nil {
		return SuperClass{}, err
	}
	manufacturer := values[epcManufacturer]
	if len(manufacturer) != 3 {
		return SuperClass{}, fmt.Errorf("EPC 0x%02X: expected 3 bytes, got %d", epcManufacturer, len(manufacturer))
	}
	reading := SuperClass{
		OperationStatus: &operationStatus,
		Protocol:        &protocol,
		FaultStatus:     &faultStatus,
		Manufacturer:    new([3]byte(manufacturer)),
	}
	if edt := values[epcProductCode]; len(edt) != 0 {
		productCode, err := decodeProductCode(edt)
		if err != nil {
			if err := r.propertyDecodeError(ctx, epcProductCode, err, required); err != nil {
				return SuperClass{}, err
			}
		} else {
			reading.ProductCode = &productCode
		}
	}
	for _, field := range []struct {
		epc      uint8
		min, max uint8
		dest     **uint8
	}{
		{EPCCurrentLimit, 0, 100, &reading.CurrentLimit},
		{EPCPowerSaving, 0x41, 0x42, &reading.PowerSaving},
	} {
		edt := values[field.epc]
		if len(edt) == 0 {
			continue
		}
		value, err := decodeByte(edt, field.min, field.max)
		if err != nil {
			if err := r.propertyDecodeError(ctx, field.epc, err, required); err != nil {
				return SuperClass{}, err
			}
			continue
		}
		*field.dest = &value
	}
	for _, field := range []struct {
		epc  uint8
		dest **uint16
	}{
		{EPCInstantaneousElectricPowerConsumption, &reading.InstantaneousElectricPowerConsumption},
		{EPCFaultDescription, &reading.FaultDescription},
		{EPCPowerLimit, &reading.PowerLimit},
	} {
		edt := values[field.epc]
		if len(edt) == 0 {
			continue
		}
		if len(edt) != 2 {
			err := fmt.Errorf("expected 2 bytes, got %d", len(edt))
			if err := r.propertyDecodeError(ctx, field.epc, err, required); err != nil {
				return SuperClass{}, err
			}
			continue
		}
		value := binary.BigEndian.Uint16(edt)
		// Appendix §2.20 reserves these codes for underflow and overflow.
		// The power limit setting uses the full uint16 range (§2.22).
		if field.epc == EPCInstantaneousElectricPowerConsumption && value >= 0xFFFE {
			continue
		}
		*field.dest = &value
	}
	if edt := values[EPCConsumedCumulativeElectricEnergy]; len(edt) != 0 {
		value, err := decodeMeterValue(edt, 999_999_999)
		if err != nil {
			if err := r.propertyDecodeError(ctx, EPCConsumedCumulativeElectricEnergy, err, required); err != nil {
				return SuperClass{}, err
			}
		} else {
			reading.ConsumedCumulativeElectricEnergy = &value
		}
	}
	if edt := values[EPCHourMeter]; len(edt) != 0 {
		reading.HourMeter, err = decodeHourMeter(edt)
		if err != nil {
			if err := r.propertyDecodeError(ctx, EPCHourMeter, err, required); err != nil {
				return SuperClass{}, err
			}
		}
	}
	return reading, nil
}

func decodeHourMeter(edt []byte) (*uint64, error) {
	if len(edt) != 5 {
		return nil, fmt.Errorf("expected 5 bytes, got %d", len(edt))
	}
	unit, err := decodeByte(edt[:1], 0x41, 0x44)
	if err != nil {
		return nil, err
	}
	count := binary.BigEndian.Uint32(edt[1:])
	if count == 0xFFFFFFFF { // Appendix §2.17 defines this as overflow.
		return nil, nil
	}
	secondsPerUnit := [...]uint64{1, 60, 3600, 86400}
	return new(uint64(count) * secondsPerUnit[unit-0x41]), nil
}
