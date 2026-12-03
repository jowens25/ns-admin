package lib

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
	"net/netip"
	"strconv"
	"strings"
)

// NTP server register offsets
const (
	ntpRegControl           uint32 = 0x00000000
	ntpRegStatus            uint32 = 0x00000004
	ntpRegVersion           uint32 = 0x0000000C
	ntpRegCountControl      uint32 = 0x00000010
	ntpRegCountReq          uint32 = 0x00000014
	ntpRegCountResp         uint32 = 0x00000018
	ntpRegCountReqDropped   uint32 = 0x0000001C
	ntpRegCountBroadcast    uint32 = 0x00000020
	ntpRegConfigControl     uint32 = 0x00000080
	ntpRegConfigMode        uint32 = 0x00000084
	ntpRegConfigVlan        uint32 = 0x00000088
	ntpRegConfigMac1        uint32 = 0x0000008C
	ntpRegConfigMac2        uint32 = 0x00000090
	ntpRegConfigIp          uint32 = 0x00000094
	ntpRegConfigIpv61       uint32 = 0x00000098
	ntpRegConfigIpv62       uint32 = 0x0000009C
	ntpRegConfigIpv63       uint32 = 0x000000A0
	ntpRegConfigReferenceId uint32 = 0x000000A4
	ntpRegUtcInfoControl    uint32 = 0x00000100
	ntpRegUtcInfo           uint32 = 0x00000104
)

var NtpRegistersOrdered = []uint32{

	ntpRegControl,
	ntpRegStatus,
	ntpRegVersion,
	ntpRegCountControl,
	ntpRegCountReq,
	ntpRegCountResp,
	ntpRegCountReqDropped,
	ntpRegCountBroadcast,
	ntpRegConfigControl,
	ntpRegConfigMode,
	ntpRegConfigVlan,
	ntpRegConfigMac1,
	ntpRegConfigMac2,
	ntpRegConfigIp,
	ntpRegConfigIpv61,
	ntpRegConfigIpv62,
	ntpRegConfigIpv63,
	ntpRegConfigReferenceId,
	ntpRegUtcInfoControl,
	ntpRegUtcInfo,
}

// Go maps are unordered, so keep the read order explicitly.
var NtpRegisters = map[uint32]uint32{
	ntpRegControl:           0,
	ntpRegStatus:            0,
	ntpRegVersion:           0,
	ntpRegCountControl:      0,
	ntpRegCountReq:          0,
	ntpRegCountResp:         0,
	ntpRegCountReqDropped:   0,
	ntpRegCountBroadcast:    0,
	ntpRegConfigControl:     0,
	ntpRegConfigMode:        0,
	ntpRegConfigVlan:        0,
	ntpRegConfigMac1:        0,
	ntpRegConfigMac2:        0,
	ntpRegConfigIp:          0,
	ntpRegConfigIpv61:       0,
	ntpRegConfigIpv62:       0,
	ntpRegConfigIpv63:       0,
	ntpRegConfigReferenceId: 0,
	ntpRegUtcInfoControl:    0,
	ntpRegUtcInfo:           0,
}

// ReadNtpRegisters is like ReadRegisters, but latches the UTC info first.
func (s *SerialInterface) ReadNtpRegisters() error {

	start, ok := s.CoreAddrs[CoreNtpServer]

	if !ok {
		return fmt.Errorf("missing start address")

	}

	for _, addr := range NtpRegistersOrdered {

		if addr == ntpRegUtcInfo {
			// Request a latch, then poll for the "ready" bit.
			if err := s.WriteReg(ntpRegUtcInfoControl+start, 0x40000000, DEBUG); err == nil {
				for i := 0; i < 10; i++ {
					ctl, err := s.ReadReg(ntpRegUtcInfoControl+start, DEBUG)
					if err != nil || ctl&0x80000000 == 0 {
						continue
					}
					if v, err := s.ReadReg(addr+start, DEBUG); err == nil {

						NtpRegisters[addr] = v
						break
					}
				}
			}
			// NOTE: the Python original falls through and reads the
			// register again below. Add a `continue` here if that
			// wasn't intended.
		}

		val, err := s.ReadReg(addr+start, DEBUG)
		if err != nil {
			return fmt.Errorf("read 0x%08x: %w", addr+start, err)
		}
		NtpRegisters[addr] = val

	}

	return nil

}

var IpModeFlag uint8 = 1 // 1 is ipv4 and 2 is ipv6

func (s *SerialInterface) WriteNtpRegisters(start uint32) error {

	s.WriteReg(start+ntpRegConfigMac1, NtpRegisters[ntpRegConfigMac1], DEBUG)
	s.WriteReg(start+ntpRegConfigMac2, NtpRegisters[ntpRegConfigMac2], DEBUG)
	s.WriteReg(start+ntpRegConfigControl, 0x00000004, DEBUG)

	s.WriteReg(start+ntpRegConfigMode, NtpRegisters[ntpRegConfigMode], DEBUG)
	s.WriteReg(start+ntpRegConfigControl, 0x00000001, DEBUG)

	s.WriteReg(start+ntpRegConfigReferenceId, NtpRegisters[ntpRegConfigReferenceId], DEBUG)
	s.WriteReg(start+ntpRegConfigControl, 0x00000010, DEBUG)

	s.WriteReg(start+ntpRegConfigIp, NtpRegisters[ntpRegConfigIp], DEBUG)
	s.WriteReg(start+ntpRegConfigControl, 0x00000008, DEBUG)

	if IpModeFlag == 2 {
		s.WriteReg(start+ntpRegConfigIpv61, NtpRegisters[ntpRegConfigIpv61], DEBUG)
		s.WriteReg(start+ntpRegConfigIpv62, NtpRegisters[ntpRegConfigIpv62], DEBUG)
		s.WriteReg(start+ntpRegConfigIpv63, NtpRegisters[ntpRegConfigIpv63], DEBUG)
		s.WriteReg(start+ntpRegConfigControl, 0x00000008, DEBUG)
	}

	s.WriteReg(start+ntpRegControl, NtpRegisters[ntpRegControl], DEBUG)

	s.WriteReg(start+ntpRegCountControl, NtpRegisters[ntpRegCountControl], DEBUG)

	return nil

}

// regToMac takes the MAC1 (4 bytes) and MAC2 (low 2 bytes) registers.
func regToMac(reg1, reg2 uint32) string {
	b := [6]byte{
		byte(reg1), byte(reg1 >> 8), byte(reg1 >> 16), byte(reg1 >> 24),
		byte(reg2), byte(reg2 >> 8),
	}
	return fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x", b[0], b[1], b[2], b[3], b[4], b[5])
}

func macToReg(mac string) (uint32, uint32, error) {
	parts := strings.Split(mac, ":")
	if len(parts) != 6 {
		return 0, 0, fmt.Errorf("invalid MAC %q: expected 6 octets, got %d", mac, len(parts))
	}

	var b [6]uint32
	for i, p := range parts {
		n, err := strconv.ParseUint(p, 16, 8) // bitSize 8 rejects values > 0xff
		if err != nil {
			return 0, 0, fmt.Errorf("invalid octet %q in MAC %q: %w", p, mac, err)
		}
		b[i] = uint32(n)
	}

	reg1 := b[0] | b[1]<<8 | b[2]<<16 | b[3]<<24
	reg2 := b[4] | b[5]<<8
	return reg1, reg2, nil
}

func IntToIP4(nn uint32) string {
	var buf [4]byte
	binary.LittleEndian.PutUint32(buf[:], nn)
	return netip.AddrFrom4(buf).String()
}

func IP4ToInt(ip string) uint32 {
	// Ensure the address is actually an IPv4 address

	addr, err := netip.ParseAddr(ip)

	if err != nil {
		log.Println(err.Error())
		return 0
	}

	// As4() returns the address as a [4]byte array
	bytes := addr.As4()

	// Convert the 4 bytes into a big-endian uint32
	return binary.LittleEndian.Uint32(bytes[:])

}

func uint32ToRefId(in uint32) string {
	buf := []byte{0, 0, 0, 0}
	binary.BigEndian.PutUint32(buf[:], in)

	n := bytes.IndexByte(buf, 0)
	if n == -1 {
		return string(buf)
	}
	return string(buf[:n])
}

func RefIdToUint32(in string) uint32 {

	bs := []byte(in)

	var temp_data uint32 = 0x00000000
	if len(bs) == 1 {
		temp_data |= uint32(bs[0])
		temp_data = temp_data << 24
	} else if len(bs) == 2 {
		temp_data |= uint32(bs[0])
		temp_data = temp_data << 8
		temp_data |= uint32(bs[1])
		temp_data = temp_data << 16
	} else if len(bs) == 3 {
		temp_data |= uint32(bs[0])
		temp_data = temp_data << 8
		temp_data |= uint32(bs[1])
		temp_data = temp_data << 8
		temp_data |= uint32(bs[2])
		temp_data = temp_data << 8
	} else if len(bs) >= 4 {
		temp_data |= uint32(bs[0])
		temp_data = temp_data << 8
		temp_data |= uint32(bs[1])
		temp_data = temp_data << 8
		temp_data |= uint32(bs[2])
		temp_data = temp_data << 8
		temp_data |= uint32(bs[3])
	}
	return temp_data
}

func uint32sToIPv6(w0, w1, w2, w3 uint32) string {
	var buf [16]byte
	binary.LittleEndian.PutUint32(buf[0:4], w3)
	binary.LittleEndian.PutUint32(buf[4:8], w2)
	binary.LittleEndian.PutUint32(buf[8:12], w1)
	binary.LittleEndian.PutUint32(buf[12:16], w0)

	return netip.AddrFrom16(buf).String()
}

func IPv6ToUint32s(ip string) []uint32 {

	addr, err := netip.ParseAddr(ip)

	if err != nil {
		log.Println(err.Error())
		return nil
	}

	// As4() returns the address as a [4]byte array
	bytes := addr.As16()

	r1 := binary.LittleEndian.Uint32(bytes[0:4])
	r2 := binary.LittleEndian.Uint32(bytes[4:8])
	r3 := binary.LittleEndian.Uint32(bytes[8:12])
	r4 := binary.LittleEndian.Uint32(bytes[12:16])
	// Convert the 4 bytes into a big-endian uint32
	return []uint32{r4, r3, r2, r1}

}

// converts ntp register values to a ntp packet
func (s *SerialInterface) NtpReg2Pkt() map[string]string {

	res := map[string]string{}

	if NtpRegisters[ntpRegControl]&0x1 == 0 {
		res["EnableBit"] = "Disabled"
	} else {
		res["EnableBit"] = "Enabled"
	}

	if NtpRegisters[ntpRegStatus] == 1 {
		res["ErrorBit"] = "Error"
	} else {
		res["ErrorBit"] = "No Error"
	}

	res["Version"] = fmt.Sprintf("0x%08x", NtpRegisters[ntpRegVersion])

	// Little-endian bytes: [0]=mode flags, [1]=precision,
	// [2]=poll interval, [3]=stratum
	res["Stratum"] = fmt.Sprintf("%v", int(byte(NtpRegisters[ntpRegConfigMode]>>24)))
	res["PollInterval"] = fmt.Sprintf("%v", int(byte(NtpRegisters[ntpRegConfigMode]>>16)))
	res["Precision"] = fmt.Sprintf("%v", int(int8(byte(NtpRegisters[ntpRegConfigMode]>>8))))

	flags := byte(NtpRegisters[ntpRegConfigMode])
	switch flags & 0x00000003 {
	case 1:
		res["IpMode"] = "IPv4"
		IpModeFlag = 1
	case 2:
		res["IpMode"] = "IPv6"
		IpModeFlag = 2
	default:
		res["IpMode"] = "NA"
	}

	if flags&0x10 != 0 {
		res["Unicast"] = "Enabled"
	} else {
		res["Unicast"] = "Disabled"
	}

	if flags&0x20 != 0 {
		res["Multicast"] = "Enabled"
	} else {
		res["Multicast"] = "Disabled"
	}
	if flags&0x40 != 0 {
		res["Broadcast"] = "Enabled"
	} else {
		res["Broadcast"] = "Disabled"
	}

	res["MacAddress"] = regToMac(NtpRegisters[ntpRegConfigMac1], NtpRegisters[ntpRegConfigMac2])

	res["Requests"] = fmt.Sprintf("%v", int(NtpRegisters[ntpRegCountReq]))

	res["Responses"] = fmt.Sprintf("%v", int(NtpRegisters[ntpRegCountResp]))

	res["Dropped"] = fmt.Sprintf("%v", int(NtpRegisters[ntpRegCountReqDropped]))

	res["Broadcasts"] = fmt.Sprintf("%v", int(NtpRegisters[ntpRegCountBroadcast]))

	vlan := NtpRegisters[ntpRegConfigVlan]
	if vlan&0x00010000 == 0 {
		res["VlanEnable"] = "Disabled"
	} else {
		res["VlanEnable"] = "Enabled"
	}

	vlan &= 0x0000FFFF

	res["Vlan"] = fmt.Sprintf("0x%04x", vlan)

	ip0 := NtpRegisters[ntpRegConfigIp]
	ip1 := NtpRegisters[ntpRegConfigIpv61]
	ip2 := NtpRegisters[ntpRegConfigIpv62]
	ip3 := NtpRegisters[ntpRegConfigIpv63]

	if res["IpMode"] == "IPv4" {
		IpModeFlag = 1

		res["IpAddress"] = fmt.Sprintf("%v", IntToIP4(ip0))

	} else {

		IpModeFlag = 2

		res["IpAddress"] = fmt.Sprintf("%v", uint32sToIPv6(ip0, ip1, ip2, ip3))

	}

	res["ReferenceId"] = uint32ToRefId(NtpRegisters[ntpRegConfigReferenceId])

	if NtpRegisters[ntpRegUtcInfo]&0x00000100 == 0 {
		res["Smearing"] = "Disabled"
	} else {
		res["Smearing"] = "Enabled"
	}

	if NtpRegisters[ntpRegUtcInfo]&0x00000200 == 0 {
		res["Leap61InProgress"] = "Disabled"
	} else {
		res["Leap61InProgress"] = "Enabled"
	}

	if NtpRegisters[ntpRegUtcInfo]&0x00000400 == 0 {
		res["Leap59InProgress"] = "Disabled"
	} else {
		res["Leap59InProgress"] = "Enabled"
	}

	if NtpRegisters[ntpRegUtcInfo]&0x00000800 == 0 {
		res["Leap61"] = "Disabled"
	} else {
		res["Leap61"] = "Enabled"
	}

	if NtpRegisters[ntpRegUtcInfo]&0x00001000 == 0 {
		res["Leap59"] = "Disabled"
	} else {
		res["Leap59"] = "Enabled"
	}
	if NtpRegisters[ntpRegUtcInfo]&0x00002000 == 0 {
		res["UTCOffset"] = "Disabled"
	} else {
		res["UTCOffset"] = "Enabled"
	}

	res["UTCOffsetValue"] = fmt.Sprintf("%v", NtpRegisters[ntpRegUtcInfo]>>16&0x0000FFFF)

	return res
}

func (s *SerialInterface) NtpPkt2Reg(pkt map[string]string) {

	for k, v := range pkt {

		switch k {
		case "MacAddress":

			r1, r2, err := macToReg(v)
			if err != nil {
				return
			}
			NtpRegisters[ntpRegConfigMac1] = r1
			NtpRegisters[ntpRegConfigMac2] = r2

		case "IpMode":

			// clear the bottom two bits for ip mode
			NtpRegisters[ntpRegConfigMode] &^= 0x00000003

			if v == "IPv4" {
				IpModeFlag = 1
				NtpRegisters[ntpRegConfigMode] |= 0x00000001

			} else if v == "IPv6" {
				IpModeFlag = 2
				NtpRegisters[ntpRegConfigMode] |= 0x00000002
			}

		case "IpAddress":

			if IpModeFlag == 1 {
				NtpRegisters[ntpRegConfigIp] = IP4ToInt(v)

			} else if IpModeFlag == 2 {
				regs := IPv6ToUint32s(v)
				NtpRegisters[ntpRegConfigIp] = regs[0]
				NtpRegisters[ntpRegConfigIpv61] = regs[1]
				NtpRegisters[ntpRegConfigIpv62] = regs[2]
				NtpRegisters[ntpRegConfigIpv63] = regs[3]
			}

		case "Unicast":

			if v == "Enabled" {
				NtpRegisters[ntpRegConfigMode] |= 0x00000010
			}

		case "Multicast":

			if v == "Enabled" {
				NtpRegisters[ntpRegConfigMode] |= 0x00000020
			}

		case "Broadcast":
			if v == "Enabled" {
				NtpRegisters[ntpRegConfigMode] |= 0x00000040
			}

		case "ReferenceId":
			NtpRegisters[ntpRegConfigReferenceId] = RefIdToUint32(v)

		case "Precision":

			tempPrecision, err := strconv.ParseInt(v, 10, 32)
			if err != nil {
				log.Println(err.Error())
			}

			NtpRegisters[ntpRegConfigMode] &^= 0x0000FF00

			NtpRegisters[ntpRegConfigMode] |= (uint32(tempPrecision) & 0x000000FF) << 8

		case "PollInterval":

			tempPoll, err := strconv.ParseInt(v, 10, 32)
			if err != nil {
				log.Println(err.Error())
			}

			NtpRegisters[ntpRegConfigMode] &^= 0x00FF0000

			NtpRegisters[ntpRegConfigMode] |= (uint32(tempPoll) & 0x000000FF) << 16

		case "Stratum":

			tempPoll, err := strconv.ParseInt(v, 10, 32)
			if err != nil {
				log.Println(err.Error())
			}

			NtpRegisters[ntpRegConfigMode] &^= 0xFF000000

			NtpRegisters[ntpRegConfigMode] |= (uint32(tempPoll) & 0x000000FF) << 24

		case "EnableBit":

			NtpRegisters[ntpRegControl] = 0x00000000
			if v == "Enabled" {
				NtpRegisters[ntpRegControl] |= 0x00000001
			}

		case "ClearCounts":

			if v == "Enabled" {
				NtpRegisters[ntpRegCountControl] |= 0x00000001
			}

		}

	}
}
