import asyncio
from datetime import datetime
import time
from ns2.lib.bridge import BridgeCall
from ns2.lib.time_server import NtpServer
from ns2.utils import log
from nicegui import events, ui
from ns2.ui.control_panel import controlPanel


@ui.page("/ts")
async def ts_page():

    await controlPanel()

    rsp = await BridgeCall(
        "com.novus.ns",
        "/com/novus/ns",
        "com.novus.ns.serial",
        "GetNtp",
        "",
        [],
    )

    ntp = NtpServer()

    ntp.from_dict(rsp.body[0])

    ui.label("NTP CFG").classes("text-h5")

    version = (
        ui.input(label="Version")
        .classes("w-full")
        .props("dense")
        .bind_value(ntp, "Version")
    )
