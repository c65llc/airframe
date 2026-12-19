// The generated mode plan above contains only validated class and attribute
// deltas, never a CSS expression to evaluate.
type ModeAction = { attributes: Record<string, string>; classes: string[] };
type AppliedMode = {
  attributes: Map<string, { before: string | null; applied: string }>;
  classes: Set<string>;
};
const appliedModes = new WeakMap<HTMLElement, AppliedMode>();
const defaults: Readonly<Record<string, string>> = initialGlobals;

/** Apply the selected globals to the preview's own document root. */
export function applyAirframeModes(root: HTMLElement, globals: Readonly<Record<string, unknown>>): void {
  const attributes = new Map<string, string>();
  const classes = new Set<string>();
  for (const [axis, choices] of Object.entries(modeActions)) {
    const requested = globals[axis];
    const choice = typeof requested === "string" && Object.hasOwn(choices, requested) ? requested : defaults[axis];
    const action = choice === undefined ? undefined : choices[choice];
    if (!action) continue;
    for (const [name, value] of Object.entries(action.attributes)) {
      const prior = attributes.get(name);
      if (prior !== undefined && prior !== value) throw new Error(`Airframe toolbar modes disagree on ${name}. Select compatible modes.`);
      attributes.set(name, value);
    }
    for (const name of action.classes) classes.add(name);
  }

  const previous = appliedModes.get(root);
  if (previous) {
    for (const [name, { before, applied }] of previous.attributes) {
      if (root.getAttribute(name) !== applied) continue;
      if (before === null) root.removeAttribute(name);
      else root.setAttribute(name, before);
    }
    for (const name of previous.classes) root.classList.remove(name);
  }
  const current: AppliedMode = { attributes: new Map(), classes: new Set() };
  for (const [name, value] of attributes) {
    current.attributes.set(name, { before: root.getAttribute(name), applied: value });
    root.setAttribute(name, value);
  }
  for (const name of classes) {
    if (root.classList.contains(name)) continue;
    current.classes.add(name);
    root.classList.add(name);
  }
  appliedModes.set(root, current);
}

/** Framework-neutral Storybook decorator; the Story call returns its renderer's value. */
export function withAirframeModes<T>(Story: () => T, context: { globals: Readonly<Record<string, unknown>> }): T {
  if (typeof document !== "undefined") applyAirframeModes(document.documentElement, context.globals);
  return Story();
}
