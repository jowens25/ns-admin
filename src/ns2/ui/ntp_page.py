import asyncio
from datetime import datetime
import json
import time
from ns2.lib.bridge import BridgeCall
from ns2.lib.time_server import NtpServer
from ns2.utils import log
from nicegui import events, ui
from ns2.ui.control_panel import controlPanel

ntp = {}


async def get_ntp_counts():
    global ntp
    rsp = await BridgeCall(
        "com.novus.ns",
        "/com/novus/ns",
        "com.novus.ns.serial",
        "GetNtpCounts",
        "",
        [],
    )

    if rsp.error_name:
        log.info(rsp.error_name)
        return
    ntp.update(rsp.body[0])


async def update_ntp():
    global ntp
    rsp = await BridgeCall(
        "com.novus.ns",
        "/com/novus/ns",
        "com.novus.ns.serial",
        "GetNtp",
        "",
        [],
    )

    if rsp.error_name:
        log.info(rsp.error_name)
        ntp["error_name"] = rsp.error_name
        return

    if ntp.get("error_name", False):
        ntp.pop("error_name")

    ntp.update(rsp.body[0])


async def set_ntp():
    global ntp
    rsp = await BridgeCall(
        "com.novus.ns",
        "/com/novus/ns",
        "com.novus.ns.serial",
        "SetNtp",
        "a{ss}",
        [ntp],
    )

    if rsp.error_name:
        log.info(rsp.error_name)
        ntp["error_name"] = rsp.error_name
        ui.notify(rsp.error_name, type="negative")
        return

    if ntp.get("error_name", False):
        ntp.pop("error_name")

    ui.notify("Updated Ntp Config", type="positive")


@ui.page("/ntp")
async def ts_page():
    global ntp
    await controlPanel()

    await update_ntp()

    ui.timer(1.0, get_ntp_counts, immediate=False)

    err = ntp.get("error_name", False)
    if err:
        ui.label(f"unable to load ntp {err}")

        return

    ui.label("NTP CFG").classes("text-h5")

    with ui.row():

        with ui.column():

            ui.input(label="Version").props("dense").bind_value(
                ntp, "Version"
            ).disable()

        with ui.column():

            ui.input(label="Vlan").props("dense").bind_value(ntp, "Vlan")

            ui.checkbox(text="Vlan Enable").props("dense").bind_value(
                ntp,
                "VlanEnable",
                forward=lambda b: "Enabled" if b else "Disabled",
                backward=lambda val: val == "Enabled",
            )

            ui.input(label="Mac Address").props("dense").bind_value(ntp, "MacAddress")
            ui.select(label="IP Mode", options=["IPv4", "IPv6"]).bind_value(
                ntp, "IpMode"
            )
            ui.input(label="IP Address").props("dense").bind_value(ntp, "IpAddress")

            ui.checkbox(text="Unicast Mode").props("dense").bind_value(
                ntp,
                "Unicast",
                forward=lambda b: "Enabled" if b else "Disabled",
                backward=lambda val: val == "Enabled",
            )
            ui.checkbox(text="Multicast Mode").props("dense").bind_value(
                ntp,
                "Multicast",
                forward=lambda b: "Enabled" if b else "Disabled",
                backward=lambda val: val == "Enabled",
            )
            ui.checkbox(text="Broadcast Mode").props("dense").bind_value(
                ntp,
                "Broadcast",
                forward=lambda b: "Enabled" if b else "Disabled",
                backward=lambda val: val == "Enabled",
            )
            ui.checkbox(text="Clear Counts").props("dense").bind_value(
                ntp,
                "ClearCounts",
                forward=lambda b: "Enabled" if b else "Disabled",
                backward=lambda val: val == "Enabled",
            )

        with ui.column():

            ui.checkbox(text="Protocol Enable").props("dense").bind_value(
                ntp,
                "EnableBit",
                forward=lambda b: "Enabled" if b else "Disabled",
                backward=lambda val: val == "Enabled",
            )

            ui.checkbox(text="Protocol Error").props("dense").bind_value(
                ntp,
                "ErrorBit",
                forward=lambda b: "Enabled" if b else "Disabled",
                backward=lambda val: val == "Enabled",
            )

            ui.input("Requests").props("dense").bind_value(ntp, "Requests")
            ui.input("Responses").props("dense").bind_value(ntp, "Responses")
            ui.input("Dropped").props("dense").bind_value(ntp, "Dropped")
            ui.input("Broadcasts").props("dense").bind_value(ntp, "Broadcasts")

        with ui.column():

            ui.input("ReferenceID").props("dense").bind_value(ntp, "ReferenceId")

            ui.checkbox(text="Smearing").props("dense").bind_value(
                ntp,
                "Smearing",
                forward=lambda b: "Enabled" if b else "Disabled",
                backward=lambda val: val == "Enabled",
            )

            ui.checkbox(text="Leap 59").props("dense").bind_value(
                ntp,
                "Leap59",
                forward=lambda b: "Enabled" if b else "Disabled",
                backward=lambda val: val == "Enabled",
            )

            ui.checkbox(text="Leap 59 In Progress").props("dense").bind_value(
                ntp,
                "Leap59InProgress",
                forward=lambda b: "Enabled" if b else "Disabled",
                backward=lambda val: val == "Enabled",
            )

            ui.checkbox(text="Leap 61").props("dense").bind_value(
                ntp,
                "Leap61",
                forward=lambda b: "Enabled" if b else "Disabled",
                backward=lambda val: val == "Enabled",
            )

            ui.checkbox(text="Leap 61 In Progress").props("dense").bind_value(
                ntp,
                "Leap61InProgress",
                forward=lambda b: "Enabled" if b else "Disabled",
                backward=lambda val: val == "Enabled",
            )

            ui.checkbox(text="Use UTC Offset").props("dense").bind_value(
                ntp,
                "UTCOffset",
                forward=lambda b: "Enabled" if b else "Disabled",
                backward=lambda val: val == "Enabled",
            )

            ui.input("UTC Offset").props("dense").bind_value(ntp, "UTCOffsetValue")

        async def save_ntp():
            await set_ntp()
            await update_ntp()

        ui.button(text="Set", on_click=save_ntp)
