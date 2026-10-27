package lib

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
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

const (
	defaultSocketPath = "/var/lib/ns/serial.sock"
	responseTimeout   = 1500 * time.Millisecond
)

var responsePrefixes = []string{
	"$CC", "$CR", "$RC", "$RR", "$WC", "$WR", "$ER",
	"$NTP", "$PTP", "$CLK", "$PPS", "$TOD",
}

func hasResponsePrefix(line string) bool {
	for _, p := range responsePrefixes {
		if strings.HasPrefix(line, p) {
			return true
		}
	}
	return false
}

// ErrTimeout is returned when no response arrives in time.
var ErrTimeout = errors.New("timed out waiting for response")

func (s *SerialInterface) readLoop() {
	defer close(s.done)
	defer close(s.lines)

	scanner := bufio.NewScanner(s.sock)
	for scanner.Scan() {
		// errors="ignore" in Python == strip invalid UTF-8 here.
		line := strings.ToValidUTF8(scanner.Text(), "")
		if !hasResponsePrefix(line) {
			continue
		}
		select {
		case s.lines <- line:
		case <-s.quit:
			fmt.Println("quit read loop?")
			return
		}
	}
}

func (s *SerialInterface) Close() error {
	fmt.Println("closing down serial connection")
	var err error
	s.closeOnce.Do(func() {
		close(s.quit)
		err = s.sock.Close()
		<-s.done
	})
	return err
}

// catchResponse waits for the next response line, up to responseTimeout.
func (s *SerialInterface) catchResponse() (string, error) {
	timer := time.NewTimer(responseTimeout)
	defer timer.Stop()

	select {
	case line, ok := <-s.lines:
		if !ok {
			return "", io.EOF
		}
		return line, nil
	case <-timer.C:
		return "", ErrTimeout
	}
}

// transact sends a command and returns the first response line.
func (s *SerialInterface) transact(cmd string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Discard anything that arrived while nobody was waiting; it can't be
	// the answer to this command.
drain:
	for {
		select {
		case _, ok := <-s.lines:
			if !ok {
				break drain
			}
		default:
			break drain
		}
	}

	if _, err := s.sock.Write([]byte(cmd)); err != nil {
		return "", err
	}
	return s.catchResponse()
}

// calculateChecksum XORs every byte of msg.
func calculateChecksum(msg string) byte {
	var cs byte
	for i := 0; i < len(msg); i++ {
		cs ^= msg[i]
	}
	return cs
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

func (s *SerialInterface) ReadReg(addr uint32, debug bool) (uint32, error) {
	cmd := buildCommand(fmt.Sprintf("$RC,0x%08x", addr))
	if debug {
		fmt.Printf("write_data: %q\n", cmd)
	}
	resp, err := s.transact(cmd)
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
	resp, err := s.transact(cmd)
	if err != nil {
		return err
	}
	if debug {
		fmt.Printf("read__data: %s\n", resp)
	}
	return nil
}

func (s *SerialInterface) WriteCmd(cmd string) (string, error) {

	resp, err := s.transact(cmd + "\r\n")
	if err != nil {
		return "", err
	}

	return resp, nil

}
