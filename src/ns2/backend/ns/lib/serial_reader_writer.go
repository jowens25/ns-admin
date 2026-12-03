package lib

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"sync"

	"github.com/godbus/dbus/v5"
	"go.bug.st/serial"

	"bufio"

	"strings"
	"time"
)

// SerialInterface implements the com.novus.ns.serial interface
type SerialInterface struct {
	dbus *dbus.Conn

	rw io.ReadWriteCloser

	socket_path string

	mu sync.Mutex

	lines chan string
	// response prefix
	fpgaResponse chan string
	CoreAddrs    map[CoreType]uint32
	quit         chan struct{}

	Status *Status

	closeOnce sync.Once
}

const (
	defaultSocketPath = "/var/lib/ns/serial.sock"
	responseTimeout   = 1500 * time.Millisecond
)

func NewSerialInterface(path string, baud int) (*SerialInterface, error) {

	s := &SerialInterface{}

	s.CoreAddrs = make(map[CoreType]uint32)

	s.quit = make(chan struct{})

	if baud != 0 {
		mode := &serial.Mode{
			BaudRate: baud,
		}
		port, err := serial.Open(path, mode)
		log.Println("Connected to serial port...")
		if err != nil {
			return nil, err
		}
		s.rw = port

	} else {

		dialer := net.Dialer{}
		conn, err := dialer.Dial("unix", path)
		log.Println("Connected to socket...")
		if err != nil {
			return nil, err
		}
		s.rw = conn
	}

	s.lines = make(chan string, 64)
	s.fpgaResponse = make(chan string, 64)

	s.Status = &Status{
		statusStrings: make(map[string]entry),
	}

	ctx := context.Background()

	go s.Status.ClearStringsEvery2(ctx)
	go s.ReadLoop()

	return s, nil
}

// scans and sends line to lines channel
func (s *SerialInterface) ReadLoop() {

	scanner := bufio.NewScanner(s.rw)
	for scanner.Scan() {

		line := strings.ToValidUTF8(scanner.Text(), "")

		if strings.HasPrefix(line, "$RR,") || strings.HasPrefix(line, "$WR,") || strings.HasPrefix(line, "$ER,") || strings.HasPrefix(line, "$CR,") {

			select {
			case s.fpgaResponse <- line:
			default:
			}

		} else if strings.HasPrefix(line, "$GPNVS,") {

			s.Status.StoreStatusStringType(line)

		} else if strings.HasPrefix(line, "$ST,") {

			s.Status.StoreCanStringType(line)

		} else {

			// cmd response or other?

		}
	}

	fmt.Println("read loop exit")
}

func (s *SerialInterface) Close() error {
	fmt.Println("closing down serial connection")
	var err error
	s.closeOnce.Do(func() {
		close(s.quit)
		err = s.rw.Close()
	})
	return err
}

var ErrTimeout = errors.New("serial: response timeout")

// // writeRead, writes to connection, sets prefix and then waits for a response with prefix
func (s *SerialInterface) WriteReadRegister(cmd string, prefix string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	timer := time.NewTimer(1500 * time.Millisecond)
	defer timer.Stop()

	if _, err := s.rw.Write([]byte(cmd)); err != nil {
		return "", err
	}

	for {
		select {
		case rsp := <-s.fpgaResponse:

			return rsp, nil
		case <-timer.C:
			return "", ErrTimeout

		case <-s.quit:
			return "", io.ErrClosedPipe

		}
	}

}

// calculateChecksum XORs every byte of msg.
func calculateChecksum(msg string) byte {
	var cs byte
	for i := 0; i < len(msg); i++ {
		cs ^= msg[i]
	}
	return cs
}

// func (s *SerialInterface) WriteCmd(cmd string) (string, error) {
// 	resp, err := s.WriteRead(cmd+"\r\n", "temp")
// 	if err != nil {
// 		return "", err
// 	}
// 	return resp, nil
// }
