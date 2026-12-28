"""A fixed header above an independently paged message, entirely in Go widgets."""

load("render.star", "render")

def main(config):
    message = config.get("message", "The last train leaves at six. Bring your blue bag and meet me by the clock in the station.")
    title = render.FidoText("Platform 3", width = 60, height = 6, color = "#ffc983")
    first = render.FidoText(message, width = 60, height = 22)
    pages = [first] + [
        render.FidoText(message, width = 60, height = 22, page = i)
        for i in range(2, first.num_pages + 1)
    ]
    return render.Root(
        delay = 4000,
        child = render.Column(
            children = [
                render.Box(width = 64, height = 9, color = "#302417", child = title),
                render.Box(width = 64, height = 23, color = "#0d1d25", child = render.Animation(children = pages)),
            ],
        ),
    )
