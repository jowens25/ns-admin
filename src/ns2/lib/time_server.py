import asyncio
from dataclasses import dataclass
from typing import Optional
from dbus_next.signature import Variant
from ns2.lib.bridge import BusCall, GetBridge
from ns2.utils import log
import dbus_next.errors


@dataclass
class NtpServer:
    Broadcast: Optional[str] = ""
    Dropped: Optional[str] = ""
    EnableBit: Optional[str] = ""
    ErrorBit: Optional[str] = ""
    IpAddress: Optional[str] = ""
    IpMode: Optional[str] = ""
    Leap59: Optional[str] = ""
    Leap59InProgress: Optional[str] = ""
    Leap61: Optional[str] = ""
    Leap61InProgress: Optional[str] = ""
    MacAddress: Optional[str] = ""
    Multicast: Optional[str] = ""
    PollInterval: Optional[str] = ""
    Precision: Optional[str] = ""
    ReferenceId: Optional[str] = ""
    Requests: Optional[str] = ""
    Responses: Optional[str] = ""
    Smearing: Optional[str] = ""
    Stratum: Optional[str] = ""
    UTCOffset: Optional[str] = ""
    UTCOffsetValue: Optional[str] = ""
    Unicast: Optional[str] = ""
    Version: Optional[str] = ""
    Vlan: Optional[str] = ""
    VlanEnable: Optional[str] = ""

    def from_dict(d: dict):
        return NtpServer(
            Broadcast=d.get("Broadcast"),
            Dropped=d.get("Dropped"),
            EnableBit=d.get("EnableBit"),
            ErrorBit=d.get("ErrorBit"),
            IpAddress=d.get("IpAddress"),
            IpMode=d.get("IpMode"),
            Leap59=d.get("Leap59"),
            Leap59InProgress=d.get("Leap59InProgress"),
            Leap61=d.get("Leap61"),
            Leap61InProgress=d.get("Leap61InProgress"),
            MacAddress=d.get("MacAddress"),
            Multicast=d.get("Multicast"),
            PollInterval=d.get("PollInterval"),
            Precision=d.get("Precision"),
            ReferenceId=d.get("ReferenceId"),
            Requests=d.get("Requests"),
            Responses=d.get("Responses"),
            Smearing=d.get("Smearing"),
            Stratum=d.get("Stratum"),
            UTCOffset=d.get("UTCOffset"),
            UTCOffsetValue=d.get("UTCOffsetValue"),
            Unicast=d.get("Unicast"),
            Version=d.get("Version"),
            Vlan=d.get("Vlan"),
            VlanEnable=d.get("VlanEnable"),
        )
