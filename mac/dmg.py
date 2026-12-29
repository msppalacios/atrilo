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
# Everything sits in the upper part: Finder's status and path bars, when someone
# keeps them on, cover the bottom of the window.
icon_locations = {"Atrilo.app": (180, 120), "Applications": (460, 120)}
show_status_bar = False
show_pathbar = False
show_sidebar = False
