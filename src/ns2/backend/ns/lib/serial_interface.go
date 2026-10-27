package lib

import (
	"fmt"
	"log"
	"net"
	"sync"

	"github.com/godbus/dbus/v5"
)

// AccountsInterface implements the com.novus.ns.serial interface
type SerialInterface struct {
	dbus *dbus.Conn
	sock net.Conn

	socket_path string

	mu sync.Mutex

	lines chan string
	quit  chan struct{}
	done  chan struct{}

	CoreAddrs map[CoreType]uint32

	closeOnce sync.Once
}

func NewSerialInterface() (*SerialInterface, error) {

	s := &SerialInterface{}

	s.socket_path = "/var/lib/ns/serial.sock"

	s.CoreAddrs = make(map[CoreType]uint32)

	dialer := net.Dialer{}

	conn, err := dialer.Dial("unix", s.socket_path)

	log.Println("Connected to socket...")

	if err != nil {
		return nil, err
	}
	s.sock = conn
	s.lines = make(chan string, 64)
	s.quit = make(chan struct{})
	s.done = make(chan struct{})

	go s.readLoop()

	s.ReadCoreAddresses()

	if start, ok := s.CoreAddrs[CoreNtpServer]; ok {

		s.ReadNtpRegisters(start)

	}

	return s, nil
}

func (s *SerialInterface) Read(in uint32) (uint32, *dbus.Error) {

	o, err := s.ReadReg(in, true)

	if err != nil {
		return 0, &dbus.Error{
			Name: "org.freedesktop.DBus.Error",
			Body: []any{err.Error()},
		}
	}

	return o, nil
}

func (s *SerialInterface) Write(in string) (string, *dbus.Error) {
	o, err := s.WriteCmd(in)

	if err != nil {
		return "", &dbus.Error{
			Name: "org.freedesktop.DBus.Error",
			Body: []any{err.Error()},
		}
	}

	return o, nil

}

func (s *SerialInterface) ReadCoreAddresses() (map[string]string, *dbus.Error) {
	for i := uint32(0); i < 256; i++ {
		block := i * confBlockSize

		v, err := s.ReadReg(block+confTypeInstanceReg, false)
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

		base, err := s.ReadReg(block+confBaseAddrLReg, false)
		if err != nil {
			return nil, &dbus.Error{
				Name: "org.freedesktop.DBus.Error",
				Body: []any{"read core %d base address: %w", i, err},
			}
		}
		s.CoreAddrs[coreType] = base

		if coreType == CoreNtpServer {

		}
	}

	return s.ParseCoreAddrs(), nil
}

func (s *SerialInterface) GetNtp() (map[string]string, *dbus.Error) {

	if start, ok := s.CoreAddrs[CoreNtpServer]; ok {

		s.ReadNtpRegisters(start)

		return s.NtpReg2Pkt(), nil

	} else {
		return nil, &dbus.Error{
			Name: "org.freedesktop.DBus.Error",
			Body: []any{"missing start address for NTP server"},
		}

	}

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
