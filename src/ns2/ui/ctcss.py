from ns2.lib.bridge import BridgeCall
from ns2.utils import log
from nicegui import events, ui
from ns2.ui.control_panel import controlPanel

ctcss = {}


async def get_ctcss():
    global ctcss
    rsp = await BridgeCall(
        "com.novus.ns",
        "/com/novus/ns",
        "com.novus.ns.serial",
        "GetStatus",
        "",
        [],
    )

    if rsp.error_name:
        log.info(rsp.error_name)
        ctcss["error_name"] = rsp.error_name
        return

    if ctcss.get("error_name", False):
        ctcss.pop("error_name")

    for status in rsp.body[0]:
        if "5" == status.get("Type", False):
            ctcss.update(status)


@ui.page("/ctcss")
async def ctcss_page():
    global ctcss
    await controlPanel()

    ui.timer(2.0, get_ctcss)

    ui.label("CTCSS")

    with ui.column():
        ui.input(label="SCT1 Frequency").props("dense").bind_value(
            ctcss, "SCT1 Frequency"
        )
        ui.input(label="SCT1 Frequency").props("dense").bind_value(
            ctcss, "SCT2 Frequency"
        )
        ui.input(label="SCT1 Frequency").props("dense").bind_value(
            ctcss, "SCT3 Frequency"
        )
