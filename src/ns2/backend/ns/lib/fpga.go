package lib

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/godbus/dbus/v5"
)

// CoreType identifies a core listed in the config block table.
type CoreType uint32

const (
	CoreConfSlave             CoreType = 1
	CoreClkClock              CoreType = 2
	CoreClkSignalGenerator    CoreType = 3
	CoreClkSignalTimestamper  CoreType = 4
	CoreIrigSlave             CoreType = 5
	CoreIrigMaster            CoreType = 6
	CorePpsSlave              CoreType = 7
	CorePpsMaster             CoreType = 8
	CorePtpOrdinaryClock      CoreType = 9
	CorePtpTransparentClock   CoreType = 10
	CorePtpHybridClock        CoreType = 11
	CoreRedHsrPrp             CoreType = 12
	CoreRtcSlave              CoreType = 13
	CoreRtcMaster             CoreType = 14
	CoreTodSlave              CoreType = 15
	CoreTodMaster             CoreType = 16
	CoreTapSlave              CoreType = 17
	CoreDcfSlave              CoreType = 18
	CoreDcfMaster             CoreType = 19
	CoreRedTsn                CoreType = 20
	CoreTsnIic                CoreType = 21
	CoreNtpServer             CoreType = 22
	CoreNtpClient             CoreType = 23
	CoreClkFrequencyGenerator CoreType = 25
	CoreSynceNode             CoreType = 26
	CorePpsClkToPps           CoreType = 27
	CorePtpServer             CoreType = 28
	CorePtpClient             CoreType = 29
	CoreClkDynamicControl     CoreType = 30
	CoreClkDynamicSource      CoreType = 31
	CoreClkCrossTimestamper   CoreType = 32
	CorePhyConfiguration      CoreType = 10000
	CoreI2cConfiguration      CoreType = 10001
	CoreIoConfiguration       CoreType = 10002
	CoreEthernetTestplatform  CoreType = 10003
	CoreMinSwitch             CoreType = 10004
	CoreEeprom                CoreType = 10005
	CoreMux                   CoreType = 10006
	CorePmPower               CoreType = 10009
	CoreAxiFaultRecorder      CoreType = 10010
	CoreAdjustmentMonitor     CoreType = 10011
	CoreDesignInfo            CoreType = 10012
	CoreConfExt               CoreType = 20000
)

// Config block layout
const (
	confBlockSize       = 16
	confTypeInstanceReg = 0x00000000
	confBaseAddrLReg    = 0x00000004
)

type FPGA struct {
	CoreAddrs map[CoreType]uint32
}

func (s *SerialInterface) ReadCoreAddresses() (map[string]string, *dbus.Error) {
	for i := uint32(0); i < 256; i++ {
		block := i * confBlockSize

		v, err := s.ReadReg(block+confTypeInstanceReg, DEBUG)
		if err != nil {

			return nil, &dbus.Error{
				Name: "org.freedesktop.DBus.Error",
				Body: []any{"read core %d type: %w", i, err},
			}

		}

		coreType := CoreType((v >> 16) & 0xFFFF)
		instance := v & 0xFFFF

		if i == 0 && (coreType != CoreConfSlave || instance != 1) {
			return nil, &dbus.Error{
				Name: "org.freedesktop.DBus.Error",
				Body: []any{"not a conf block at the address expected"},
			}
		}
		if v == 0 {
			break // end of table
		}

		fmt.Printf("core type %d\n", coreType)

		base, err := s.ReadReg(block+confBaseAddrLReg, DEBUG)
		if err != nil {
			return nil, &dbus.Error{
				Name: "org.freedesktop.DBus.Error",
				Body: []any{"read core %d base address: %w", i, err},
			}
		}
		s.CoreAddrs[coreType] = base

	}

	return s.ParseCoreAddrs(), nil
}

func (s *SerialInterface) ReadReg(addr uint32, debug bool) (uint32, error) {
	cmd := buildCommand(fmt.Sprintf("$RC,0x%08x", addr))
	if debug {
		fmt.Printf("write_data: %q\n", cmd)
	}
	resp, err := s.WriteReadRegister(cmd, "$RR")
	if err != nil {
		return 0, err
	}
	if debug {
		fmt.Printf("read__data: %s\n", resp)
	}
	return parseRegValue(resp)
}

func (s *SerialInterface) WriteReg(addr, data uint32, debug bool) error {
	cmd := buildCommand(fmt.Sprintf("$WC,0x%08x,0x%08x", addr, data))
	if debug {
		fmt.Printf("write_data: %q\n", cmd)
	}
	resp, err := s.WriteReadRegister(cmd, "$WR")
	if err != nil {
		return err
	}
	if debug {
		fmt.Printf("read__data: %s\n", resp)
	}
	return nil
}

// buildCommand appends "*<checksum>\r\n" to body.
func buildCommand(body string) string {
	return fmt.Sprintf("%s*%02x\r\n", body, calculateChecksum(body))
}

// parseRegValue extracts the value from e.g. "$RC,0x00000000,0x12345678*5a".
func parseRegValue(resp string) (uint32, error) {
	body, _, _ := strings.Cut(resp, "*")
	fields := strings.Split(body, ",")
	if len(fields) < 3 {
		return 0, fmt.Errorf("malformed response %q", resp)
	}
	s := strings.TrimSpace(fields[2])
	s = strings.TrimPrefix(strings.TrimPrefix(s, "0x"), "0X")
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0, fmt.Errorf("bad register value in %q: %w", resp, err)
	}
	return uint32(v), nil
}
