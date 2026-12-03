package lib

import (
	"log"
	"strings"

	"github.com/godbus/dbus/v5"
)

func (s *SerialInterface) Read(in uint32) (uint32, *dbus.Error) {

	o, err := s.ReadReg(in, DEBUG)

	if err != nil {
		return 0, &dbus.Error{
			Name: "org.freedesktop.DBus.Error",
			Body: []any{err.Error()},
		}
	}

	return o, nil
}

// write to serial port
// func (s *SerialInterface) Write(in string) (string, *dbus.Error) {
// 	o, err := s.WriteCmd(in)

// 	if err != nil {
// 		return "", &dbus.Error{
// 			Name: "org.freedesktop.DBus.Error",
// 			Body: []any{err.Error()},
// 		}
// 	}

// 	return o, nil
// }

func (s *SerialInterface) GetCards() (map[string]string, *dbus.Error) {
	res := map[string]string{}

	for prefix, str := range s.Status.statusStrings {
		res[prefix] = str.raw
	}

	return res, nil
}

func (s *SerialInterface) Copy(map[string]entry) map[string]entry {

	cp := make(map[string]entry, len(s.Status.statusStrings))

	s.mu.Lock()
	for k, v := range s.Status.statusStrings {

		cp[k] = v
	}
	s.mu.Unlock()

	return cp
}

// returns list of card and status string dicts
func (s *SerialInterface) GetStatus() ([]map[string]string, *dbus.Error) {

	res := []map[string]string{}

	for prefix, str := range s.Copy(s.Status.statusStrings) {

		if strings.HasPrefix(prefix, "$ST") {
			if m := ParseCardString(str.raw); m != nil {
				res = append(res, m)
			}

		} else if strings.HasPrefix(prefix, "$GPNVS") {
			if m := ParseStatusString(str.raw); m != nil {
				res = append(res, m)
			}
		}
	}

	if len(res) <= 0 {
		return nil, &dbus.Error{
			Name: "org.freedesktop.DBus.Error",
			Body: []any{"no status strings available / no connection?"},
		}
	}

	return res, nil
}

var StatusBytes = []string{
	"String ID",
	"Time",
	"Date",
	"GPS Lock",
	"Number Of Sats In View",
	"Error Byte",
	"Frequency Difference",
	"PPS Difference",
	"Frequency Correction",
	"DAC Value",
	"Power Supply",
	"Power Supply",
}

var FrequencyMeasurement = []string{
	"String ID",
	"Frequency Loop Period",
	"DAC Voltage",
	"Frequency Per Second",
	"Loop Period",
	"Antenna Monitor",
	"Sine Output RMS",
	"Battery Voltage",
	"Temperature",
}

var PPSAlignment = []string{
	"String ID",
	"PPS Stability Enabled",
	"PPS Disciplining to GPS",
	"PPS Output Type",
	"PPS Difference",
	"PPS Avg Difference",
	"PPS Avg Count",
	"PPS Sync Threshold",
	"PPS Pull Cal Factor",
	"PPS Active Time Cal Factor",
	"Frequency Variance",
	"Frequency Var Threshold",
	"PPS Stable Mode Post Warmup",
	"PPS Slope Indicator",
	"PPS Slope Cal Factor",
	"PPS Slope Distance",
	"Phase Pulse to wave",
	"Pulse Aligned",
	"Target Pulse Alignment",
}

func ParseStatusString(line string) map[string]string {
	fields := strings.Split(line, ",")
	//fmt.Println(fields)
	//fmt.Println(len(fields))
	m := make(map[string]string)

	string_id := fields[1]
	PacketLabels := []string{}

	if string_id == "7" && len(fields) == 13 {
		PacketLabels = StatusBytes
	} else if string_id == "9" && len(fields) == 13 {
		PacketLabels = FrequencyMeasurement
	} else if string_id == "10" && len(fields) == 25 {
		PacketLabels = PPSAlignment
	}

	if len(PacketLabels) > 0 {

		for i, f := range PacketLabels {
			m[f] = fields[i+1]
		}
		return m
	}
	return nil
}

func ParseCardString(line string) map[string]string {
	fields := strings.Split(line, ",")
	m := make(map[string]string)
	if fields[2] == "0" { // power supply

		m["Slot"] = fields[1]
		m["Type"] = fields[2]
		m["State"] = fields[3]
		m["Temperature"] = fields[4]
		m["Input Voltage"] = fields[5]
		m["Input Current"] = fields[6]
		m["Output Voltage"] = fields[7]
		m["Fan Voltage"] = fields[8]
		m["Fan PWM Frequency"] = fields[9]
		m["Fan Duty Cycle"] = fields[10]
		m["Fan Speed"] = fields[11]

		return m

	} else if fields[2] == "1" { // time server

	} else if fields[2] == "2" { // sine dist

	} else if fields[2] == "3" { // pps dist

		m["Slot"] = fields[1]
		m["Type"] = fields[2]
		m["Input Amplitude"] = fields[3]
		m["Channel1 Output Voltage"] = fields[4]
		m["Channel2 Output Voltage"] = fields[5]
		m["Channel3 Output Voltage"] = fields[6]
		m["Channel4 Output Voltage"] = fields[7]
		m["Channel5 Output Voltage"] = fields[8]
		m["Hi Threshold"] = fields[9]
		m["Lo Threshold"] = fields[10]
		m["ErrorBytes"] = fields[11]

	} else if fields[2] == "4" { // irig

	} else if fields[2] == "5" { // ctcss

		m["Slot"] = fields[1]
		m["Type"] = fields[2]
		m["SCT1 Frequency"] = fields[3]
		m["SCT2 Frequency"] = fields[4]
		m["SCT3 Frequency"] = fields[5]
		//m["SCT0Frequency"] = fields[6]
		//m["MajorAlarm"] = fields[7]
		//m["MinorAlarm"] = fields[8]

		return m

	} else {
		log.Println(line)
		log.Println(fields[2])
	}

	return nil

}
