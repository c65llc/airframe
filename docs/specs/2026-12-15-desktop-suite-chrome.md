# UIJIG desktop chrome

Part of [UIJIG #37](https://github.com/c65llc/ui-jig/issues/37).

Starboard, Gantry and Airframe use the same achromatic desktop palette and bar heights. Desktop consumers apply the roles within their project shell. The existing role names and appearance variants remain available for browser and editor integrations.

- Use neutral surfaces, borders and selected states around the working canvas.
- Limit colour to app glyphs, focus on the canvas, semantic statuses and user content.
- Pair status indicators with text or an accessible name. Status label roles provide enough contrast for text.
- Use a 38 px titlebar for the open folder path and search and a 42 px workspace bar for project controls. Keep a separate window for each app.
- Search the active app by default. Offer opt-in results and contextual links for related records in the same checkout when they are available.
- Hold text contrast at 4.5:1 on raised and selected surfaces. Mid Gray is an inspection backdrop. Desktop muted text uses a separate lighter value.

Airframe owns the token source and runs the suite's contrast checks. Gantry holds the shared chrome rulings and Starboard validates the existing widget bindings. Consumers adopt a merged base commit through the existing extends pins.
