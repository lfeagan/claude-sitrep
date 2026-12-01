# The themes

There are more than 25 themes, most with a dark and a light form, and sitrep picks the side your terminal is on. A theme never repaints the terminal's background, only the rows, the bars and the marks. `SITREP_THEME=<name>` in `sitrep.conf` chooses one, and `sitrep colors` shows every theme in its own colors, lets you pick one, and lets you change single colors (see [the color tool](COLORS.md)). Every theme and its mood is listed in [the settings](SETTINGS.md#the-themes).

Ten of them are shown here, each on the same four sessions: one needs you, one has recent activity, one is working and one is snoozed.

![Six themes on a dark terminal: eighties, homebrew, nord, tokyo, volcano and gameboy](img/themes-dark.png)

![Four themes on a light terminal: paper, novel, bossa-nova and arctic](img/themes-light.png)

<a id="colour-blindness"></a>
## Color blindness

What needs you never depends on color alone: it has a `●` and the word `waiting`, and a snoozed session has a `○`. The `cvd-safe` theme uses only blue and orange, apart in lightness. The picture shows it as it would look with normal sight, and with simulated protanopia and deuteranopia:

![The cvd-safe theme as seen with normal sight, and simulated protanopia and deuteranopia](img/cvd.png)

Every theme must keep a session that needs you clearly lighter than one with recent activity on a dark terminal, and deeper on a light one, so that the difference does not rest on hue alone. [The color tool's design note](COLORS.md#reviewing-a-theme-by-eye-and-for-color-blindness) says how to render any theme and its color-blind views.

## Pictures

The pictures here and in the README, and the 1280 by 640 picture for the GitHub social preview (`docs/img/social-preview.png`, uploaded by hand in the repository settings), are made from the program itself on made-up sessions: `make screenshots` redraws them, and `docs/theme-shots/readme_shots.py` draws them in windows and rewrites each as a palette PNG, which is a fraction of the size. Regenerate them only when the look changes, since every new version of a picture stays in the history.
