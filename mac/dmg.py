# The disk image window: the app, the Applications folder, and one quiet line
# about the first start.
format = "UDZO"
files = [defines["app"]]  # noqa: F821, dmgbuild provides it
symlinks = {"Applications": "/Applications"}
background = "mac/dmg-background.png"
window_rect = ((200, 160), (640, 400))
default_view = "icon-view"
icon_size = 112
text_size = 13
icon_locations = {"Atrilo.app": (180, 180), "Applications": (460, 180)}
