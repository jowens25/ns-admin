package lib

import (
	"fmt"

	"github.com/godbus/dbus/v5"
)

func (s *SerialInterface) GetNtp() (map[string]string, *dbus.Error) {

	_, ok := s.CoreAddrs[CoreNtpServer]
	if !ok {

		_, err := s.ReadCoreAddresses()

		if err != nil {
			return nil, &dbus.Error{
				Name: "org.freedesktop.DBus.Error",
				Body: []any{"failed to read core addresses"},
			}

		}
	}

	s.ReadNtpRegisters()

	return s.NtpReg2Pkt(), nil

}

func (s *SerialInterface) GetNtpCounts() (map[string]string, *dbus.Error) {

	start, ok := s.CoreAddrs[CoreNtpServer]
	if !ok {

		_, err := s.ReadCoreAddresses()

		if err != nil {
			return nil, &dbus.Error{
				Name: "org.freedesktop.DBus.Error",
				Body: []any{"failed to read core addresses"},
			}

		}
	}

	res := map[string]string{}

	if v, err := s.ReadReg(ntpRegCountReq+start, DEBUG); err == nil {

		res["Requests"] = fmt.Sprintf("%v", int(v))
	}

	if v, err := s.ReadReg(ntpRegCountResp+start, DEBUG); err == nil {

		res["Responses"] = fmt.Sprintf("%v", int(v))
	}
	if v, err := s.ReadReg(ntpRegCountReqDropped+start, DEBUG); err == nil {

		res["Dropped"] = fmt.Sprintf("%v", int(v))
	}
	if v, err := s.ReadReg(ntpRegCountBroadcast+start, DEBUG); err == nil {

		res["Broadcasts"] = fmt.Sprintf("%v", int(v))
	}

	return res, nil

}

func (s *SerialInterface) SetNtp(pkt map[string]string) (string, *dbus.Error) {

	s.NtpPkt2Reg(pkt)

	if start, ok := s.CoreAddrs[CoreNtpServer]; ok {

		s.WriteNtpRegisters(start)
		return "write complete", nil

	} else {
		return "", &dbus.Error{
			Name: "org.freedesktop.DBus.Error",
			Body: []any{"missing start address for NTP server"},
		}

	}

}
