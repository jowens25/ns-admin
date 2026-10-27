from dataclasses import dataclass
from typing import Optional
import asyncio
from pprint import pprint

Ucm_CoreConfig_ConfSlaveCoreType = 1
Ucm_CoreConfig_ClkClockCoreType = 2
Ucm_CoreConfig_ClkSignalGeneratorCoreType = 3
Ucm_CoreConfig_ClkSignalTimestamperCoreType = 4
Ucm_CoreConfig_IrigSlaveCoreType = 5
Ucm_CoreConfig_IrigMasterCoreType = 6
Ucm_CoreConfig_PpsSlaveCoreType = 7
Ucm_CoreConfig_PpsMasterCoreType = 8
Ucm_CoreConfig_PtpOrdinaryClockCoreType = 9
Ucm_CoreConfig_PtpTransparentClockCoreType = 10
Ucm_CoreConfig_PtpHybridClockCoreType = 11
Ucm_CoreConfig_RedHsrPrpCoreType = 12
Ucm_CoreConfig_RtcSlaveCoreType = 13
Ucm_CoreConfig_RtcMasterCoreType = 14
Ucm_CoreConfig_TodSlaveCoreType = 15
Ucm_CoreConfig_TodMasterCoreType = 16
Ucm_CoreConfig_TapSlaveCoreType = 17
Ucm_CoreConfig_DcfSlaveCoreType = 18
Ucm_CoreConfig_DcfMasterCoreType = 19
Ucm_CoreConfig_RedTsnCoreType = 20
Ucm_CoreConfig_TsnIicCoreType = 21
Ucm_CoreConfig_NtpServerCoreType = 22
Ucm_CoreConfig_NtpClientCoreType = 23
Ucm_CoreConfig_ClkFrequencyGeneratorCoreType = 25
Ucm_CoreConfig_SynceNodeCoreType = 26
Ucm_CoreConfig_PpsClkToPpsCoreType = 27
Ucm_CoreConfig_PtpServerCoreType = 28
Ucm_CoreConfig_PtpClientCoreType = 29
Ucm_CoreConfig_ClkDynamicControlCoreType = 30
Ucm_CoreConfig_ClkDynamicSourceCoreType = 31
Ucm_CoreConfig_ClkCrossTimestamperCoreType = 32
Ucm_CoreConfig_PhyConfigurationCoreType = 10000
Ucm_CoreConfig_I2cConfigurationCoreType = 10001
Ucm_CoreConfig_IoConfigurationCoreType = 10002
Ucm_CoreConfig_EthernetTestplatformType = 10003
Ucm_CoreConfig_MinSwitchCoreType = 10004
Ucm_CoreConfig_EepromCoreType = 10005
Ucm_CoreConfig_MuxCoreType = 10006
Ucm_CoreConfig_PmPowerCoreType = 10009
Ucm_CoreConfig_AxiFaultRecorderType = 10010
Ucm_CoreConfig_AdjustmentMonitorType = 10011
Ucm_CoreConfig_DesignInfoType = 10012
Ucm_CoreConfig_ConfExtCoreType = 20000

cmd_response_prefixes = (
    "$CC",
    "$CR",
    "$RC",
    "$RR",
    "$WC",
    "$WR",
    "$ER",
    "$NTP",
    "$PTP",
    "$CLK",
    "$PPS",
    "$TOD",
)


@dataclass
class TimeServer:

    # 0 is checksum error
    # 1 is unknown command
    # 2 is read erorr
    # 3 is writer error
    # 4 is access timed out

    def __init__(self):
        self.path = "/var/lib/ns/serial.sock"

    async def create(self):
        self.reader, self.writer = await asyncio.open_unix_connection(self.path)

    async def cleanup(self):
        await self.writer.close()
        await self.writer.wait_closed()

    async def catch_response(self, addr: str):
        try:
            async with asyncio.timeout(1.5):
                while True:
                    async for response in self.read_responses():
                        # if addr in response:
                        return response

        except TimeoutError:
            print("time out in catch response")
            raise

    async def read_responses(self):
        buffer = b""
        while True:
            chunk = await self.reader.read(256)
            if not chunk:
                break
            buffer += chunk
            *lines, buffer = buffer.split(b"\n")
            for line in lines:
                str_line = line.decode(encoding="utf-8", errors="ignore")
                if str_line.startswith(cmd_response_prefixes):
                    yield str_line

    async def write_cmd(self, cmd: str):
        self.writer.write(cmd.encode("utf-8", errors="ignore"))
        await self.writer.drain()

    def calculate_checksum(self, msg: str):
        checksum = 0
        for ch in msg:
            checksum = checksum ^ ord(ch)
        return checksum

    async def read_reg(self, addr, data: list, debug: bool = False):

        write_data = f"$RC,0x{addr:08x}"
        checksum = self.calculate_checksum(write_data)
        write_data += f"*{checksum:02x}\r\n"
        if debug:
            print(f"write_data: {write_data}")
        await self.write_cmd(write_data)
        try:
            response = await self.catch_response(f"0x{addr:08x}")
            if debug:
                print(f"read__data: {response}")
            data[0] = int(response.split("*")[0].split(",")[2], 16)
            return 0
        except TimeoutError:
            return -1

    async def write_reg(self, addr, data: list, debug: bool = False):

        write_data = f"$WC,0x{addr:08x},0x{data[0]:08x}"
        checksum = self.calculate_checksum(write_data)
        write_data += f"*{checksum:02x}\r\n"
        if debug:
            print(f"write_data: {write_data}")
        await self.write_cmd(write_data)
        try:
            response = await self.catch_response(f"0x{addr:08x}")
            if debug:
                print(f"read__data: {response}")
            # data[0] = int(response.split("*")[0].split(",")[2], 16)
            return 0
        except TimeoutError:
            return -1

    async def read_core_addresses(self):
        Ucm_Config_BlockSize = 16
        Ucm_Config_TypeInstanceReg = 0

        Ucm_Config_BaseAddrLReg = 0x00000004

        temp_data = [0]
        address_start = 0

        error_code = 0

        for i in range(256):

            if 0 == await self.read_reg(
                (
                    0x00000000
                    + ((i * Ucm_Config_BlockSize) + Ucm_Config_TypeInstanceReg)
                ),
                temp_data,
            ):

                if (i == 0) and (
                    (
                        ((temp_data[0] >> 16) & 0x0000FFFF)
                        != Ucm_CoreConfig_ConfSlaveCoreType
                    )
                    or (((temp_data[0] >> 0) & 0x0000FFFF) != 1)
                ):

                    # // cout << "ERROR: " << "not a conf block at the address expected" << endl
                    error_code = -1
                    print("not conf block  at address expected")
                    break

                elif temp_data[0] == 0:
                    # print("temp data == 0")
                    break

                else:

                    core_type = (temp_data[0] >> 16) & 0x0000FFFF
                    print(f"core type {core_type}")
                    # // int core_instance_nr = ((temp_data >> 0) & 0x0000FFFF)
                    if 0 == await self.read_reg(
                        (
                            0x00000000
                            + ((i * Ucm_Config_BlockSize) + Ucm_Config_BaseAddrLReg)
                        ),
                        temp_data,
                    ):

                        # temp_config.address_range_low = temp_data
                        address_start = temp_data[0]

                        if core_type == Ucm_CoreConfig_ConfSlaveCoreType:
                            print("conf core")
                        if Ucm_CoreConfig_ClkClockCoreType:
                            self.clkRegs.StartAddr = address_start
                        if core_type == Ucm_CoreConfig_PpsSlaveCoreType:
                            self.ppsRegs.StartAddr = address_start

                        if core_type == Ucm_CoreConfig_PtpOrdinaryClockCoreType:
                            self.ptpRegs.StartAddr = address_start

                        if core_type == Ucm_CoreConfig_TodSlaveCoreType:
                            self.todRegs.StartAddr = address_start

                        if core_type == Ucm_CoreConfig_NtpServerCoreType:
                            self.ntpRegs.StartAddr = address_start

                        if core_type == Ucm_CoreConfig_SynceNodeCoreType:
                            self.synceRegs.StartAddr = address_start

                        # if core_type ==  Ucm_CoreConfig_PhyConfigurationCoreType:
                        #    self.phyConfRegs.StartAddr = address_start

            else:
                print("read failed")
                break

        return error_code

    async def read_registers(self, start_addr, registers: dict):
        temp_data = [0]
        for reg_addr, val in registers.items():
            await self.read_reg(reg_addr + start_addr, temp_data)
            registers[reg_addr] = temp_data[0]

    async def read_ntp_registers(self, start_addr, registers: dict):
        temp_data = [0]
        for reg_addr, val in registers.items():
            if reg_addr == 0x00000104:  # utc info
                temp_data[0] = 0x40000000

                if 0 == await self.write_reg(0x00000100 + start_addr, temp_data, True):

                    for i in range(10):

                        if 0 == await self.read_reg(0x00000100 + start_addr, temp_data):
                            if (temp_data[0] & 0x80000000) != 0:
                                if 0 == await self.read_reg(
                                    reg_addr + start_addr, temp_data
                                ):
                                    registers[reg_addr] = temp_data[0]
                                    break

            if 0 == await self.read_reg(reg_addr + start_addr, temp_data, True):
                registers[reg_addr] = temp_data[0]


@dataclass
class NtpServer:
    StartAddr: Optional[int] = 0
    EnableBit: Optional[str] = "Disabled"
    ErrorBit: Optional[str] = "None"
    Version: Optional[str] = "0x00000000"
    MacAddress: Optional[str] = "00:00:00:00:00:00"
    Stratum: Optional[int] = 15
    PollInterval: Optional[int] = 0
    Precision: Optional[int] = 0
    IpMode: Optional[str] = "NA"
    UnicastEnable: Optional[int] = -1
    MulticastEnable: Optional[int] = -1
    BroadcastEnable: Optional[int] = -1

    def __init__(self):

        self.Registers = {
            0x00000000: 0,  # "ControlReg"
            0x00000004: 0,  # "StatusReg"
            0x0000000C: 0,  # "VersionReg"
            0x00000010: 0,  # "CountControlReg"
            0x00000014: 0,  # "CountReqReg"
            0x00000018: 0,  # "CountRespReg"
            0x0000001C: 0,  # "CountReqDroppedReg"
            0x00000020: 0,  # "CountBroadcastReg"
            0x00000080: 0,  # "ConfigControlReg"
            0x00000084: 0,  # "ConfigModeReg"
            0x00000088: 0,  # "ConfigVlanReg"
            0x0000008C: 0,  # "ConfigMac1Reg"
            0x00000090: 0,  # "ConfigMac2Reg"
            0x00000094: 0,  # "ConfigIpReg"
            0x00000098: 0,  # "ConfigIpv61Reg"
            0x0000009C: 0,  # "ConfigIpv62Reg"
            0x000000A0: 0,  # "ConfigIpv63Reg"
            0x000000A4: 0,  # "ConfigReferenceIdReg"
            0x00000100: 0,  # "UtcInfoControlReg"
            0x00000104: 0,  # "UtcInfoReg"
        }

    def parse_register_values(self):
        for reg_addr, val in self.Registers.items():
            print(val)
            match reg_addr:
                case 0x00000000:
                    if val & 0x00000001 == 0:
                        self.EnableBit = "Disabled"
                    else:
                        self.EnableBit = "Enabled"
                case 0x00000004:
                    self.ErrorBit = "Error" if val == 1 else "No Error"

                case 0x0000000C:
                    self.Version = f"0x{val:08x}"
                # case 0x00000010:  # "CountControlReg"

                # case 0x00000014:  # "CountReqReg"
                # case 0x00000018:  # "CountRespReg"
                # case 0x0000001C:  # "CountReqDroppedReg"
                # case 0x00000020:  # "CountBroadcastReg"
                # case 0x00000080:  # "ConfigControlReg"
                case 0x00000084:  # "ConfigModeReg"
                    data = val.to_bytes(4, "little")
                    self.Stratum = data[3]
                    self.PollInterval = data[2]
                    self.Precision = data[1]

                    if data[0] & 0x00000003 == 1:
                        self.IpMode = "IPv4"
                    elif data[0] & 0x00000003 == 2:
                        self.IpMode = "IPv6"
                    else:
                        self.IpMode = "NA"

                    self.UnicastEnable = data[0] & 0x00000010 != 0
                    self.MulticastEnable = data[0] & 0x00000020 != 0
                    self.BroadcastEnable = data[0] & 0x00000040 != 0

                # case 0x00000088:  # "ConfigVlanReg"
                case 0x0000008C:  # "ConfigMac1Reg"
                    self.MacAddress = self.parse_mac(
                        self.Registers[0x0000008C], self.Registers[0x00000090]
                    )
                # case 0x00000090:  # "ConfigMac2Reg"

                # case 0x00000094:  # "ConfigIpReg"
                # case 0x00000098:  # "ConfigIpv61Reg"
                # case 0x0000009C:  # "ConfigIpv62Reg"
                # case 0x000000A0:  # "ConfigIpv63Reg"
                # case 0x000000A4:  # "ConfigReferenceIdReg"
                # case 0x00000100:  # "UtcInfoControlReg"
                # case 0x00000104:  # "UtcInfoReg"

    def parse_mac(self, reg1val, reg2val):
        """accepts mac 1 and mac 2"""
        b = reg1val.to_bytes(4, "little") + reg2val.to_bytes(2, "little")
        return ":".join(f"{x:02x}" for x in b)


async def main():

    ts = TimeServer()
    await ts.create()

    ntp = NtpServer()
    ntp.StartAddr = 0xB0020000

    await ts.read_ntp_registers(ntp.StartAddr, ntp.Registers)

    ntp.parse_register_values()
    # pprint(ts)
    pprint(ntp)


asyncio.run(main())
