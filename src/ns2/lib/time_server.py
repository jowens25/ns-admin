from typing import Optional
from nicegui import binding


@binding.bindable_dataclass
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

    def from_dict(self, d: dict):
        self.Broadcast = d.get("Broadcast")
        self.Dropped = d.get("Dropped")
        self.EnableBit = d.get("EnableBit")
        self.ErrorBit = d.get("ErrorBit")
        self.IpAddress = d.get("IpAddress")
        self.IpMode = d.get("IpMode")
        self.Leap59 = d.get("Leap59")
        self.Leap59InProgress = d.get("Leap59InProgress")
        self.Leap61 = d.get("Leap61")
        self.Leap61InProgress = d.get("Leap61InProgress")
        self.MacAddress = d.get("MacAddress")
        self.Multicast = d.get("Multicast")
        self.PollInterval = d.get("PollInterval")
        self.Precision = d.get("Precision")
        self.ReferenceId = d.get("ReferenceId")
        self.Requests = d.get("Requests")
        self.Responses = d.get("Responses")
        self.Smearing = d.get("Smearing")
        self.Stratum = d.get("Stratum")
        self.UTCOffset = d.get("UTCOffset")
        self.UTCOffsetValue = d.get("UTCOffsetValue")
        self.Unicast = d.get("Unicast")
        self.Version = d.get("Version")
        self.Vlan = d.get("Vlan")
        self.VlanEnable = d.get("VlanEnable")
