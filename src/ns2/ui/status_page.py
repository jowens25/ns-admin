import asyncio
from dataclasses import dataclass, fields, field
from datetime import datetime
import time
from typing import Optional
from ns2.lib.bridge import BridgeCall
from ns2.utils import log
from nicegui import binding, ui
from ns2.ui.control_panel import controlPanel

LastSeen = "last"
Visible = "visible"
Time = "Time (UTC)"
Date = "Date"
GPS1 = "GPS1 Lock"
GPS2 = "GPS2 Lock"
Sats1 = "Sats1 In View"
Sats2 = "Sats2 In View"
Channel = "Channel Faults"
Power = "Power Supply Faults"
Error = "Error Message"
Antenna1 = "Antenna1 Status"
Antenna2 = "Antenna2 Status"


string1Map = {
    LastSeen: 0,
    Visible: False,
    Time: "",
    Date: "",
    GPS1: "",
    GPS2: "",
    Sats1: "",
    Sats2: "",
    Channel: "",
    Power: "",
    Error: "",
    Antenna1: "",
    Antenna2: "",
}


Ch1Vrms = "Ch1 Vrms"
Ch2Vrms = "Ch2 Vrms"
Ch3Vrms = "Ch3 Vrms"
Ch4Vrms = "Ch4 Vrms"
Ch5Vrms = "Ch5 Vrms"
Ch6Vrms = "Ch6 Vrms"
Ch7Vrms = "Ch7 Vrms"
Ch8Vrms = "Ch8 Vrms"


string2Map = {
    LastSeen: 0,
    Visible: False,
    Time: "",
    Date: "",
    Ch1Vrms: "",
    Ch2Vrms: "",
    Ch3Vrms: "",
    Ch4Vrms: "",
    Ch5Vrms: "",
    Ch6Vrms: "",
    Ch7Vrms: "",
    Ch8Vrms: "",
}


Ps1 = "Ps1 V"
Ps2 = "Ps2 V"
Ps3 = "Ps3 V"
Ps4 = "Ps4 V"
Ps5 = "Ps5 V"
Ps6 = "Ps6 V"
Ps7 = "Ps7 V"
Ps8 = "Ps8 V"
BIT = "BIT"

Temperature = "Temperature (C)"
string3Map = {
    LastSeen: 0,
    Visible: False,
    Time: "",
    Date: "",
    Ps1: "",
    Ps2: "",
    Ps3: "",
    Ps4: "",
    Ps5: "",
    Ps6: "",
    Ps7: "",
    Ps8: "",
    BIT: "",
    Temperature: "",
}


Ch9Vrms = "Ch9 Vrms"
Ch10Vrms = "Ch10 Vrms"
Ch11Vrms = "Ch11 Vrms"
Ch12Vrms = "Ch12 Vrms"
Ch13Vrms = "Ch13 Vrms"
Ch14Vrms = "Ch14 Vrms"
Ch15Vrms = "Ch15 Vrms"
Ch16Vrms = "Ch16 Vrms"

string4Map = {
    LastSeen: 0,
    Visible: False,
    Time: "",
    Date: "",
    Ch9Vrms: "",
    Ch10Vrms: "",
    Ch11Vrms: "",
    Ch12Vrms: "",
    Ch13Vrms: "",
    Ch14Vrms: "",
    Ch15Vrms: "",
    Ch16Vrms: "",
}

Pot = "Potentiometer"
FanPwm = "Fan PWM %"

string5Map = {
    LastSeen: 0,
    Visible: False,
    Time: "",
    Date: "",
    Pot: "",
    FanPwm: "",
    Temperature: "",
}


ActivePCBAssembly = "Active PCB Assembly"
GNSSLock = "GNSS Lock"
InputError = "Input Error"
ChannelStatusWord = "Channel Status Word"
PrimaryPSStatus = "Primary PS Status"
SecondaryPSStatus = "Secondary PS Status"
ActivePCBStatus = "Active PCB Status"
ChecksumStatus = "Checksum Status"
ChannelFaultBin = "Channel Fault Bin"
PrimaryPCBAmpStatus = "Primary PCB Amp Status"
BackupPCBAmpStatus = "Backup PCB Amp Status"


SatsInView = "Satelites In View"
ErrorByte = "Error Byte"
FreqDiff = "Frequency Difference"
PPSDiff = "PPS Difference"
FreqCorrectionSlice = "Frequency Correction Slice"
DACValue = "DAC Value"


string6Map = {
    LastSeen: 0,
    Visible: False,
    ActivePCBAssembly: "",
    GNSSLock: "",
    InputError: "",
    ChannelStatusWord: "",
    PrimaryPSStatus: "",
    SecondaryPSStatus: "",
    ActivePCBStatus: "",
    ChecksumStatus: "",
    ChannelFaultBin: "",
    PrimaryPCBAmpStatus: "",
    BackupPCBAmpStatus: "",
}

string7Map = {
    LastSeen: 0,
    Visible: False,
    Time: "",
    Date: "",
    GNSSLock: "",
    SatsInView: "",
    ErrorByte: "",
    FreqDiff: "",
    PPSDiff: "",
    FreqCorrectionSlice: "",
    DACValue: "",
    Ps1: "",
    Ps2: "",
}


def parseGps(string: str):
    if string == "A":
        return "Valid"
    elif string == "V":
        return "Not Valid"
    else:
        return string


def parseTime(string: str):

    if string == "" or string == "":
        return string

    try:
        time_str = f"{int(string):06d}"
        dt_obj = datetime.strptime(time_str, "%H%M%S")
        return dt_obj.time()

    except Exception as e:
        log.info(e)
        return string


def parseDate(string: str):

    if string == "" or string == "":
        return string
    try:
        dt_object = datetime.strptime(string, "%m%d%y")
        return dt_object.date()
    except Exception as e:
        log.info(e)
        return string


def parseSats(string: str):
    if string == "N":
        return "N/A"
    else:
        return string


def parseAnt(string: str):
    if string == "0":
        return "Ok"
    elif string == "1":
        return "Error"
    else:
        return string


def parseBit(string: str):
    if string == "0":
        return "Ok"
    elif string == "1":
        return "Fail"
    else:
        return string


def parseGpsOther(string: str):
    if string == "A":
        return "Locked"
    elif string == "V":
        return "Unlocked"
    else:
        return string


def parseInputError(string: str):
    if string == "0":
        return "Ok"
    elif string == "1":
        return "A Error"
    elif string == "2":
        return "B Error"
    else:
        return string


# this class represents some of the hardware cards and data we have
@dataclass
class Hardware:
    Slot0: Optional[dict] = field(default_factory=dict)
    Slot1: Optional[dict] = field(default_factory=dict)
    Slot2: Optional[dict] = field(default_factory=dict)
    Slot3: Optional[dict] = field(default_factory=dict)
    Slot4: Optional[dict] = field(default_factory=dict)
    Slot5: Optional[dict] = field(default_factory=dict)
    String7: Optional[dict] = field(default_factory=dict)
    String10: Optional[dict] = field(default_factory=dict)
    String9: Optional[dict] = field(default_factory=dict)
    Cards: Optional[list] = field(default_factory=list)
    # Error: Optional[str] = ""


hw = Hardware()


def StatusString(s: dict):
    with ui.row():
        ui.label("STRING")
        ui.table(rows=[s]).props("flat dense")


def CardWidget(s: dict):
    with ui.row():
        ui.label("CARD")
        ui.table(rows=[s]).props("flat dense")


async def hardware_get_latest():
    global hw
    rsp = await BridgeCall(
        "com.novus.ns",
        "/com/novus/ns",
        "com.novus.ns.serial",
        "GetStatus",
        "",
        [],
    )
    if rsp.error_name:
        log.error(rsp.error_name)
        return

    for s in rsp.body[0]:
        if s.get("Slot") == "0":
            hw.Slot0.update(s)
        elif s.get("Slot") == "1":
            hw.Slot1.update(s)
        elif s.get("Slot") == "2":
            hw.Slot2.update(s)
        elif s.get("Slot") == "3":
            hw.Slot3.update(s)
        elif s.get("Slot") == "4":
            hw.Slot4.update(s)
        elif s.get("Slot") == "5":
            hw.Slot5.update(s)

        elif s.get("String ID") == "9":
            hw.String9.update(s)
        elif s.get("String ID") == "10":
            hw.String10.update(s)
        elif s.get("String ID") == "7":
            hw.String7.update(s)


def render_slot(slot: dict):
    # with ui.row():
    with ui.card().tight().props("flat dense"):
        for k in slot:
            ui.input(k).bind_value(slot, k).props("dense")


def render_sct_card(slot: dict):
    pass
    # with ui.card().tight().props("flat dense"):


@ui.page("/")
async def root_status_page():
    global hw
    await controlPanel()
    await hardware_get_latest()
    ui.timer(2.0, hardware_get_latest)

    # with ui.tabs().classes("w-full") as tabs:

    # with ui.grid(columns=4):


#
#    render_slot(hw.Slot0)
#
#    render_slot(hw.Slot1)
#
#    render_slot(hw.Slot4)
#    render_slot(hw.String9)
#    render_slot(hw.String7)
#    render_slot(hw.String10)

# render_slot(hw.Slot4)

# # init page load, if reading task, cancel and start one.
# if SerialTask and not SerialTask.done():
#     SerialTask.cancel()

# SerialTask = asyncio.create_task(read_socket())

# ui.label("Status Strings").classes("text-h5")
# # ui.label("string 7:")
# # ui.label().bind_text_from(string7, "value")
# with ui.tabs().classes("w-full").props("align=left") as tabs:
#     ch1 = ui.tab("Channels 1-8").bind_visibility_from(string2Map, "visible")
#     ch2 = ui.tab("Channels 9-16").bind_visibility_from(string4Map, "visible")
#     fb = ui.tab("Fault Bytes").bind_visibility_from(string1Map, "visible")
#     ps = ui.tab("Power Supplies").bind_visibility_from(string3Map, "visible")
#     sen = ui.tab("Sensors").bind_visibility_from(string5Map, "visible")
#     stat = ui.tab("Status Bytes, Standard").bind_visibility_from(
#         string6Map, "visible"
#     )
#     statBytes = ui.tab("Status Bytes").bind_visibility_from(string7Map, "visible")
# with ui.tab_panels(tabs, value=statBytes).classes("w-full"):

#     with ui.tab_panel(ch1):
#         StringViewer("Channels 1-8", string2Map)
#     with ui.tab_panel(ch2):
#         StringViewer("Channels 9-16", string4Map)
#     with ui.tab_panel(fb):
#         StringViewer("Fault Bytes", string1Map)
#     with ui.tab_panel(ps):
#         StringViewer("Power Supplies", string3Map)
#     with ui.tab_panel(sen):
#         StringViewer("Sensors", string5Map)
#     with ui.tab_panel(stat):
#         StringViewer("Status Bytes, Standard", string6Map)
#     with ui.tab_panel(statBytes):
#         StringViewer("Status Bytes", string7Map)

# def serial_connect_cb():
#     global SerialTask
#     if SerialTask is None or SerialTask.done():
#         # log.info("created new reader")
#         SerialTask = asyncio.create_task(read_socket())

# ui.timer(2.0, serial_connect_cb)
