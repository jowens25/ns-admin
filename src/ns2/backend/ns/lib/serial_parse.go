package lib

import "fmt"

func (s *SerialInterface) ParseCoreAddrs() map[string]string {

	res := map[string]string{}

	for core_type, base_address := range s.CoreAddrs {

		if core_type == 1 {
			res["CoreConfSlave"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 2 {
			res["CoreClkClock"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 3 {
			res["CoreClkSignalGenerator"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 4 {
			res["CoreClkSignalTimestamper"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 5 {
			res["CoreIrigSlave"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 6 {
			res["CoreIrigMaster"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 7 {
			res["CorePpsSlave"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 8 {
			res["CorePpsMaster"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 9 {
			res["CorePtpOrdinaryClock"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 10 {
			res["CorePtpTransparentClock"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 11 {
			res["CorePtpHybridClock"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 12 {
			res["CoreRedHsrPrp"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 13 {
			res["CoreRtcSlave"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 14 {
			res["CoreRtcMaster"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 15 {
			res["CoreTodSlave"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 16 {
			res["CoreTodMaster"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 17 {
			res["CoreTapSlave"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 18 {
			res["CoreDcfSlave"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 19 {
			res["CoreDcfMaster"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 20 {
			res["CoreRedTsn"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 21 {
			res["CoreTsnIic"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 22 {
			res["CoreNtpServer"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 23 {
			res["CoreNtpClient"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 25 {
			res["CoreClkFrequencyGenerator"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 26 {
			res["CoreSynceNode"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 27 {
			res["CorePpsClkToPps"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 28 {
			res["CorePtpServer"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 29 {
			res["CorePtpClient"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 30 {
			res["CoreClkDynamicControl"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 31 {
			res["CoreClkDynamicSource"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 32 {
			res["CoreClkCrossTimestamper"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 10000 {
			res["CorePhyConfiguration"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 10001 {
			res["CoreI2cConfiguration"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 10002 {
			res["CoreIoConfiguration"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 10003 {
			res["CoreEthernetTestplatform"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 10004 {
			res["CoreMinSwitch"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 10005 {
			res["CoreEeprom"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 10006 {
			res["CoreMux"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 10009 {
			res["CorePmPower"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 10010 {
			res["CoreAxiFaultRecorder"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 10011 {
			res["CoreAdjustmentMonitor"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 10012 {
			res["CoreDesignInfo"] = fmt.Sprintf("0x%08x", base_address)
		}
		if core_type == 20000 {
			res["CoreConfExt"] = fmt.Sprintf("0x%08x", base_address)
		}

	}

	return res

}
