// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
import { test, expect } from "./test.ts";
import { openFolds, openFiles, hostFiles, expectNoAxeViolations, cspViolations } from "./helpers.ts";

const component = "design-system/components/outline-row.yaml";
const fixture = {
  "airframe.yaml": `version: 1
content: design-system
modes:
  density: {values: [compact, standard], base: standard, binding: runtime}
platforms:
  macos: {emit: [swift], out: {swift: generated/Tokens.swift}}
  android: {emit: [kotlin], out: {kotlin: generated/Tokens.kt}, options: {package: example}}
`,
  "design-system/tokens/gap.tokens.json": '{"gap":{"$type":"number","$value":8,"$extensions":{"com.c65llc.airframe":{"modes":{"density:compact":4}}}}}',
  [component]: `# Preserve row metadata
id: outline-row
noun: Outline row
shared: true
contract:
  properties:
    text: {type: string, default: ""}
    enabled: {type: boolean, default: true}
    depth: {type: integer, default: 0, minimum: 0}
    appearance: {type: enum, default: plain, values: [plain, accent]}
  states:
    disabled: {enabled: false}
  events:
    commit: [text]
`,
};

test("native default controls round-trip all kinds and emit both platform defaults", async ({ page }) => {
  const errors: string[] = [];
  const csp = cspViolations(page);
  page.on("pageerror", error => errors.push(error.message));
  await page.goto("./"); await openFiles(page, fixture);
  await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
  const form = page.getByRole("form", { name: "Edit component outline-row", exact: true });
  await openFolds(form);
  const properties = form.locator('[id="field-contract.properties"]');
  const before = JSON.parse(await properties.inputValue());
  const states = await form.locator('[id="field-contract.states"]').inputValue();
  const events = await form.locator('[id="field-contract.events"]').inputValue();
  const text = 'Café 🐟\n"العربية"';
  await form.getByLabel("Default for text", { exact: true }).fill(text);
  expect(await form.getByLabel("Default for text", { exact: true }).evaluate((field: HTMLTextAreaElement) => field.scrollHeight <= field.clientHeight + 1)).toBe(true);
  const checkbox = await form.getByLabel("Default for enabled", { exact: true }).boundingBox();
  expect(checkbox).not.toBeNull();
  expect(checkbox?.width).toBeLessThanOrEqual(24);
  expect(checkbox?.height).toBeLessThanOrEqual(24);
  await form.getByLabel("Default for enabled", { exact: true }).uncheck();
  await form.getByLabel("Default for depth", { exact: true }).fill("7");
  await form.getByLabel("Default for appearance", { exact: true }).selectOption({ label: "accent" });
  expect(JSON.parse(await properties.inputValue())).toEqual({
    ...before,
    text: { ...before.text, default: text }, enabled: { ...before.enabled, default: false },
    depth: { ...before.depth, default: 7 }, appearance: { ...before.appearance, default: "accent" },
  });
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await expect(form.getByRole("button", { name: "Save", exact: true })).toBeEnabled();
  await form.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.locator('main .edit__status')).toHaveText(/^Saved:/);
  const saved = await hostFiles(page);
  for (const [path, value] of Object.entries(fixture)) if (path !== component) expect(saved[path]).toBe(value);
  expect(saved[component]).toContain("# Preserve row metadata");
  expect(saved["generated/Tokens.swift"]).toContain("depth: Int = 7");
  expect(saved["generated/Tokens.kt"]).toContain("depth: Long = 7L");
  expect(saved["generated/Tokens.swift"]).toContain("enabled: Bool = false");
  expect(saved["generated/Tokens.kt"]).toContain("enabled: Boolean = false");
  await openFiles(page, saved, "reopened typed defaults");
  await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
  await openFolds(form);
  await expect(form.getByLabel("Default for text", { exact: true })).toHaveValue(text);
  await expect(form.getByLabel("Default for enabled", { exact: true })).not.toBeChecked();
  await expect(form.getByLabel("Default for depth", { exact: true })).toHaveValue("7");
  await expect(form.getByLabel("Default for appearance", { exact: true })).toHaveValue("1");
  await expect(form.locator('[id="field-contract.states"]')).toHaveValue(states);
  await expect(form.locator('[id="field-contract.events"]')).toHaveValue(events);
  await expectNoAxeViolations(page);
  expect(errors).toEqual([]); expect(csp).toEqual([]);

});

test("unfinished, unsafe and below-minimum integers refuse Preview without writes", async ({ page }) => {
  await page.goto("./"); await openFiles(page, fixture);
  await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
  const form = page.getByRole("form", { name: "Edit component outline-row", exact: true });
  await openFolds(form);
  const initial = await hostFiles(page);
  for (const value of ["-", "9007199254740993", "-1"]) {
    await form.getByLabel("Default for depth", { exact: true }).fill(value);
    await form.getByRole("button", { name: "Preview", exact: true }).click();
    await expect(page.getByRole("region", { name: "Preview", exact: true })).toContainText("Nothing would be written");
    await expect(form.getByRole("button", { name: "Save", exact: true })).toBeDisabled();
    await expect(form.getByLabel("Default for depth", { exact: true })).toHaveValue(value);
    expect(await hostFiles(page)).toEqual(initial);
  }
  await form.getByLabel("Default for depth", { exact: true }).fill("2");
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await expect(form.getByRole("button", { name: "Save", exact: true })).toBeEnabled();
  await form.getByLabel("Default for depth", { exact: true }).fill("3");
  await expect(page.getByRole("region", { name: "Preview", exact: true })).toHaveCount(0);
  expect(await hostFiles(page)).toEqual(initial);
});

test("integer minimum controls preserve drafts, validate, save, reopen and remove constraints", async ({ page }) => {
  const errors: string[] = [];
  const csp = cspViolations(page);
  page.on("pageerror", error => errors.push(error.message));
  await page.goto("./"); await openFiles(page, fixture);
  await expect(page).toHaveTitle(/Airframe/);
  await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
  const form = page.getByRole("form", { name: "Edit component outline-row", exact: true });
  await openFolds(form);
  await expect(form).toBeVisible();
  await expect(page.locator("vite-error-overlay")).toHaveCount(0);
  const minimum = form.getByLabel("Minimum for depth", { exact: true });
  const initial = await hostFiles(page);
  await expect(minimum).toHaveValue("0");
  await minimum.focus(); await expect(minimum).toBeFocused();
  for (const value of ["-", "1e309", "-9007199254740993", "1e-400", "1.5"]) {
    await minimum.fill(value);
    await form.getByRole("button", { name: "Preview", exact: true }).click();
    await expect(page.getByRole("region", { name: "Preview", exact: true })).toContainText("Nothing would be written");
    await expect(form.getByRole("button", { name: "Save", exact: true })).toBeDisabled();
    await expect(minimum).toHaveValue(value);
    expect(await hostFiles(page)).toEqual(initial);
  }
  await form.getByLabel("Default for depth", { exact: true }).fill("2");
  await minimum.fill("1.5");
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await expect(form.getByRole("button", { name: "Save", exact: true })).toBeEnabled();
  await form.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.locator('main .edit__status')).toHaveText(/^Saved:/);
  const saved = await hostFiles(page);
  expect(saved[component]).toContain("minimum: 1.5");
  expect(saved["generated/Tokens.swift"]).toContain("Swift.Double(_value) >= 1.5");
  expect(saved["generated/Tokens.kt"]).toContain("_value.toDouble() < (1.5).toDouble()");
  await openFiles(page, saved, "reopened minimum constraint");
  await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
  await openFolds(form);
  await expect(minimum).toHaveValue("1.5");
  await expect(form.getByLabel("Default for depth", { exact: true })).toHaveValue("2");
  await expectNoAxeViolations(page);
  await page.setViewportSize({ width: 390, height: 844 });
  // An edit page puts nothing in the Inspector, so no pane covers the narrow form.
  await expect(page.locator(".pane")).toBeHidden();
  await minimum.scrollIntoViewIfNeeded();
  await minimum.click();
  const box = await minimum.boundingBox();
  if (!box) throw new Error("Minimum control could not be measured");
  expect(box.x).toBeGreaterThanOrEqual(0);
  expect(box.x + box.width).toBeLessThanOrEqual(390);
  await minimum.fill("");
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await expect(form.getByRole("button", { name: "Save", exact: true })).toBeEnabled();
  await form.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.locator('main .edit__status')).toHaveText(/^Saved:/);
  const removed = await hostFiles(page);
  expect(removed[component]).not.toContain("minimum:");
  expect(removed["generated/Tokens.swift"]).not.toContain("Swift.Double(_value) >= 1.5");
  expect(removed["generated/Tokens.kt"]).not.toContain("_value.toDouble() < (1.5).toDouble()");
  await openFiles(page, removed, "reopened without minimum");
  await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
  await openFolds(form);
  await expect(minimum).toHaveValue("");
  expect(errors).toEqual([]); expect(csp).toEqual([]);
  // WebKit screenshot synchronization injects a stylesheet; capture only after
  // the entire functional flow has passed its unchanged strict CSP assertions.
  await page.setViewportSize({ width: 1280, height: 720 });
  await minimum.scrollIntoViewIfNeeded();
  await test.info().attach("Minimum authoring desktop", { body: await page.screenshot(), contentType: "image/png" });
  await page.setViewportSize({ width: 390, height: 844 });
  await minimum.scrollIntoViewIfNeeded();
  await test.info().attach("Minimum authoring narrow", { body: await page.screenshot(), contentType: "image/png" });
});


test("property definition controls create enum contracts, preserve references and remove with reopen", async ({ page }) => {
  const errors: string[] = []; const csp = cspViolations(page);
  page.on("pageerror", error => errors.push(error.message));
  await page.goto("./"); await openFiles(page, fixture);
  const edit = async () => page.evaluate(() => {location.hash = "#/components/outline-row/edit";});
  await edit();
  const form = page.getByRole("form", {name:"Edit component outline-row",exact:true});
  await openFolds(form);
  const preview = () => form.getByRole("button", {name:"Preview",exact:true}).click();
  const save = form.getByRole("button", {name:"Save",exact:true});
  const initial = await hostFiles(page);
  const nameFor = async (current: string) => {
    const names = form.locator("[data-property-index] input");
    await expect.poll(() => names.evaluateAll((inputs, value) => inputs.some(input => (input as HTMLInputElement).value === value), current)).toBe(true);
    const index = (await names.evaluateAll(inputs => inputs.map(input => (input as HTMLInputElement).value))).indexOf(current);
    if (index < 0) throw new Error(`Missing property name: ${current}`);
    return names.nth(index);
  };
  await (await nameFor("text")).fill("caption");
  await preview();
  await expect(page.getByRole("region",{name:"Preview",exact:true})).toContainText("Nothing would be written");
  await expect(save).toBeDisabled(); expect(await hostFiles(page)).toEqual(initial);
  await (await nameFor("caption")).fill("text");
  await form.getByRole("button",{name:"Add property",exact:true}).click();
  const name = form.getByLabel("Name for property 5",{exact:true});
  await expect(name).toBeFocused(); await name.fill("mode");
  await form.getByLabel("Type for mode",{exact:true}).selectOption("enum");
  const members = form.getByLabel("Enum members for mode",{exact:true});
  await members.fill("plain\nplain"); await preview();
  await expect(page.getByRole("region",{name:"Preview",exact:true})).toContainText("Nothing would be written");
  await expect(save).toBeDisabled(); expect(await hostFiles(page)).toEqual(initial);
  await members.fill("plain\naccent");
  expect(await members.evaluate((field: HTMLTextAreaElement) => field.scrollHeight <= field.clientHeight + 1)).toBe(true);
  await form.getByLabel("Default for mode",{exact:true}).selectOption({label:"accent"});
  await preview(); await expect(save).toBeEnabled(); await save.click();
  await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
  const saved = await hostFiles(page);
  for (const [path,value] of Object.entries(fixture)) if (path !== component) expect(saved[path]).toBe(value);
  expect(saved[component]).toContain("# Preserve row metadata");
  expect(saved["generated/Tokens.swift"]).toContain("mode: ModeValue = .accent");
  expect(saved["generated/Tokens.kt"]).toContain("mode: ModeValue = ModeValue.Accent");
  await openFiles(page,saved,"reopened property definitions"); await edit();
  await expect(await nameFor("mode")).toHaveValue("mode"); await expect(members).toHaveValue("plain\naccent");
  await expectNoAxeViolations(page);
  await page.setViewportSize({width:390,height:844});
  await expect(page.locator(".pane")).toBeHidden();
  await members.scrollIntoViewIfNeeded();
  const box = await members.boundingBox(); if (!box) throw new Error("Missing enum members control");
  expect(box.x).toBeGreaterThanOrEqual(0); expect(box.x+box.width).toBeLessThanOrEqual(390);
  await form.getByRole("button",{name:"Remove property mode",exact:true}).click();
  await expect(form.getByLabel("Name for property 4",{exact:true})).toBeFocused();
  await preview(); await save.click(); await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
  const removed = await hostFiles(page);
  expect(removed["generated/Tokens.swift"]).not.toContain("mode: Mode");
  expect(removed["generated/Tokens.kt"]).not.toContain("mode: Mode");
  await openFiles(page,removed,"reopened without mode"); await edit();
  await expect(form.getByLabel("Name for property 5",{exact:true})).toHaveCount(0);
  expect(errors).toEqual([]); expect(csp).toEqual([]);
  await page.setViewportSize({width:1280,height:720});
  await form.getByLabel("Name for property 1",{exact:true}).scrollIntoViewIfNeeded();
  await test.info().attach("Property authoring desktop",{body:await page.screenshot(),contentType:"image/png"});
});


test("duplicate contract names refuse Preview before serializing any member", async ({page}) => {
  await page.goto("./"); await openFiles(page,fixture);
  await page.evaluate(()=>{location.hash="#/components/outline-row/edit";});
  const form=page.getByRole("form",{name:"Edit component outline-row",exact:true});
  await openFolds(form);
  const before=await hostFiles(page);
  for (const [key,label,text] of [
    ["properties","Runtime properties",'{"text":{"type":"string","default":"first","default":"second"}}'],
    ["states","State presets",'{"editing":{"text":"first","text":"second"}}'],
    ["events","Events and payloads",'{"commit":["text"],"commit":[]}'],
  ] as const) {
    const field=form.locator(`[id="field-contract.${key}"]`); const original=await field.inputValue();
    await field.fill(text); await form.getByRole("button",{name:"Preview",exact:true}).click();
    await expect(form.locator(".edit__problems")).toContainText(`${label}: duplicate`);
    await expect(form.getByRole("button",{name:"Save",exact:true})).toBeDisabled();
    await expect(field).toHaveValue(text); expect(await hostFiles(page)).toEqual(before);
    await field.fill(original);
  }
});

test("state controls validate assignments, save and reopen without losing inherited defaults", async ({page}) => {
  const errors:string[]=[]; const csp=cspViolations(page);
  page.on("pageerror",error=>errors.push(error.message));
  await page.goto("./"); await openFiles(page,fixture);
  const edit=async()=>page.evaluate(()=>{location.hash="#/components/outline-row/edit";});
  await edit();
  const form=page.getByRole("form",{name:"Edit component outline-row",exact:true});
  await openFolds(form);
  const before=await hostFiles(page);
  const preview=()=>form.getByRole("button",{name:"Preview",exact:true}).click();
  const save=form.getByRole("button",{name:"Save",exact:true});
  await form.getByRole("button",{name:"Add state preset",exact:true}).click();
  const name=form.getByLabel("Name for state preset 2",{exact:true});
  await expect(name).toBeFocused(); await name.fill("editing");
  for (const property of ["text","enabled","depth","appearance"]) await form.getByLabel(`Assign ${property} in editing`,{exact:true}).check();
  for (const label of ["Assign text in editing","Value for enabled in editing"]) {
    const box=await form.getByLabel(label,{exact:true}).boundingBox();
    if (!box) throw new Error("Missing state checkbox");
    expect(box.width).toBeLessThanOrEqual(24); expect(box.height).toBeLessThanOrEqual(24);
  }
  const text='Café 🐟\n"العربية"';
  const content=form.getByLabel("Value for text in editing",{exact:true});
  await content.fill(text);
  expect(await content.evaluate((field:HTMLTextAreaElement)=>field.scrollHeight<=field.clientHeight+1)).toBe(true);
  await form.getByLabel("Value for enabled in editing",{exact:true}).uncheck();
  await form.getByLabel("Value for appearance in editing",{exact:true}).selectOption({label:"accent"});
  const depth=form.getByLabel("Value for depth in editing",{exact:true});
  for (const invalid of ["-","9007199254740993","-1"]) {
    await depth.fill(invalid); await preview();
    await expect(page.getByRole("region",{name:"Preview",exact:true})).toContainText("Nothing would be written");
    await expect(save).toBeDisabled(); await expect(depth).toHaveValue(invalid);
    expect(await hostFiles(page)).toEqual(before);
  }
  await depth.fill("7"); await preview(); await expect(save).toBeEnabled(); await save.click();
  await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
  const saved=await hostFiles(page);
  for (const [path,value] of Object.entries(fixture)) if (path!==component) expect(saved[path]).toBe(value);
  expect(saved[component]).toContain("# Preserve row metadata");
  expect(saved["generated/Tokens.swift"]).toContain("case .editing:");
  expect(saved["generated/Tokens.swift"]).toContain("_result.depth = 7");
  expect(saved["generated/Tokens.kt"]).toContain("State.Editing -> copy(appearance = AppearanceValue.Accent, depth = 7L, enabled = false");
  await openFiles(page,saved,"reopened state assignments"); await edit();
  await expect(content).toHaveValue(text); await expect(depth).toHaveValue("7");
  await expect(form.getByLabel("Value for enabled in editing",{exact:true})).not.toBeChecked();
  await expect(form.getByLabel("Assign enabled in disabled",{exact:true})).toBeChecked();
  await expectNoAxeViolations(page);
  await page.setViewportSize({width:390,height:844});
  await expect(page.locator(".pane")).toBeHidden();
  await content.scrollIntoViewIfNeeded(); const box=await content.boundingBox();
  if (!box) throw new Error("State text is not visible");
  expect(box.x).toBeGreaterThanOrEqual(0); expect(box.x+box.width).toBeLessThanOrEqual(390);
  await form.getByLabel("Assign enabled in editing",{exact:true}).uncheck();
  await expect(form.getByLabel("Value for enabled in editing",{exact:true})).toBeDisabled();
  await preview(); await save.click(); await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
  const omitted=await hostFiles(page); await openFiles(page,omitted,"reopened omitted state assignment"); await edit();
  await expect(form.getByLabel("Assign enabled in editing",{exact:true})).not.toBeChecked();
  await form.getByRole("button",{name:"Remove state preset editing",exact:true}).click();
  await expect(form.getByLabel("Name for state preset 1",{exact:true})).toBeFocused();
  await preview(); await save.click(); await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
  const removed=await hostFiles(page);
  await openFiles(page,removed,"reopened removed state preset"); await edit();
  await expect(form.getByLabel("Value for text in editing",{exact:true})).toHaveCount(0);
  expect(errors).toEqual([]); expect(csp).toEqual([]);
  await form.getByLabel("Name for state preset 1",{exact:true}).scrollIntoViewIfNeeded();
  const screenshot=test.info().outputPath("state-controls-narrow.png");
  await page.screenshot({path:screenshot});
  await test.info().attach("State controls narrow",{path:screenshot,contentType:"image/png"});
});

test("event controls preserve payload order, refuse unknown references and reopen saved edits", async({page})=>{
  const errors:string[]=[];const csp=cspViolations(page);
  page.on("pageerror",error=>errors.push(error.message));
  await page.goto("./");await openFiles(page,fixture);
  const edit=async()=>page.evaluate(()=>{location.hash="#/components/outline-row/edit";});
  await edit();
  const form=page.getByRole("form",{name:"Edit component outline-row",exact:true});
  await openFolds(form);
  const before=await hostFiles(page);
  const preview=()=>form.getByRole("button",{name:"Preview",exact:true}).click();
  const save=form.getByRole("button",{name:"Save",exact:true});
  await form.getByRole("button",{name:"Add event",exact:true}).click();
  const name=form.getByLabel("Name for event 2",{exact:true});await expect(name).toBeFocused();await name.fill("change");
  await form.getByRole("button",{name:"Add payload property to change",exact:true}).click();
  const first=form.getByLabel("Payload property 1 for change",{exact:true});await expect(first).toBeFocused();await first.selectOption("text");
  await form.getByRole("button",{name:"Add payload property to change",exact:true}).click();
  await form.getByLabel("Payload property 2 for change",{exact:true}).selectOption("depth");
  await form.getByRole("button",{name:"Move up payload property 2 in change",exact:true}).click();
  await expect(first).toBeFocused();await expect(first).toHaveValue("depth");
  const propertyNames=form.locator("[data-property-index] input");
  const textIndex=(await propertyNames.evaluateAll(inputs=>inputs.map(input=>(input as HTMLInputElement).value))).indexOf("text");
  if(textIndex<0)throw new Error("Missing text property");
  await propertyNames.nth(textIndex).fill("caption");
  await expect(form.getByLabel("Payload property 2 for change",{exact:true}).locator("option:checked")).toHaveText("Unknown property: text");
  await preview();await expect(page.getByRole("region",{name:"Preview",exact:true})).toContainText("Nothing would be written");
  await expect(save).toBeDisabled();expect(await hostFiles(page)).toEqual(before);
  await propertyNames.nth(textIndex).fill("text");await preview();await expect(save).toBeEnabled();await save.click();
  await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
  const saved=await hostFiles(page);
  for(const [path,value]of Object.entries(fixture))if(path!==component)expect(saved[path]).toBe(value);
  expect(saved["generated/Tokens.swift"]).toContain('case change = "change"');
  expect(saved["generated/Tokens.kt"]).toContain("enum class Event { Change, Commit }");
  await openFiles(page,saved,"reopened event payloads");await edit();
  const raw=form.locator('[id="field-contract.events"]');
  expect(JSON.parse(await raw.inputValue())).toEqual({change:["depth","text"],commit:["text"]});
  await expectNoAxeViolations(page);
  await page.setViewportSize({width:390,height:844});await expect(page.locator(".pane")).toBeHidden();
  const move=form.getByRole("button",{name:"Move down payload property 1 in change",exact:true});
  await move.scrollIntoViewIfNeeded();
  for(const button of await form.locator("[data-event-index]").getByRole("button").all()){
    const box=await button.boundingBox();if(!box)throw new Error("Event action is hidden");
    expect(box.x).toBeGreaterThanOrEqual(0);expect(box.x+box.width).toBeLessThanOrEqual(390);
  }
  await move.click();await expect(first).toHaveValue("text");
  await form.getByRole("button",{name:"Remove property 1 from change",exact:true}).click();
  await form.getByRole("button",{name:"Remove property 1 from change",exact:true}).click();
  await expect(form.getByRole("button",{name:"Add payload property to change",exact:true})).toBeFocused();
  await preview();await save.click();await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
  const empty=await hostFiles(page);await openFiles(page,empty,"reopened empty event payload");await edit();
  expect(JSON.parse(await raw.inputValue())).toEqual({change:[],commit:["text"]});
  await form.getByRole("button",{name:"Remove event change",exact:true}).click();
  await expect(form.getByLabel("Name for event 1",{exact:true})).toBeFocused();
  await preview();await save.click();await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
  const removed=await hostFiles(page);await openFiles(page,removed,"reopened removed event");await edit();
  expect(JSON.parse(await raw.inputValue())).toEqual({commit:["text"]});
  expect(removed["generated/Tokens.swift"]).not.toContain('case change = "change"');
  expect(removed["generated/Tokens.kt"]).not.toContain("Event { Change");
  expect(errors).toEqual([]);expect(csp).toEqual([]);
  await form.getByLabel("Name for event 1",{exact:true}).scrollIntoViewIfNeeded();
  const screenshot=test.info().outputPath("event-controls-narrow.png");await page.screenshot({path:screenshot});
  await test.info().attach("Event controls narrow",{path:screenshot,contentType:"image/png"});
});


test("removing the final unknown event reference retains keyboard focus", async({page})=>{
  await page.goto("./");await openFiles(page,fixture);
  await page.evaluate(()=>{location.hash="#/components/outline-row/edit";});
  const form=page.getByRole("form",{name:"Edit component outline-row",exact:true});
  await openFolds(form);
  const before=await hostFiles(page);
  const properties=form.locator('[id="field-contract.properties"]');
  for (const draft of ["{}", '{"text":']) {
    await properties.fill(draft);
    await form.locator('[id="field-contract.events"]').fill('{"commit":["text"]}');
    await expect(form.getByRole("button",{name:"Add payload property to commit",exact:true})).toBeDisabled();
    await form.getByRole("button",{name:"Remove property 1 from commit",exact:true}).click();
    await expect(form.getByLabel("Name for event 1",{exact:true})).toBeFocused();
    expect(JSON.parse(await form.locator('[id="field-contract.events"]').inputValue())).toEqual({commit:[]});
    await expect(properties).toHaveValue(draft);
  }
  expect(await hostFiles(page)).toEqual(before);
});
