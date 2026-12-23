import { test, expect, type Page } from "@playwright/test";
const id = "b139ac7f-ac97-920b-692f-8c70f5ab8753";
const url = "/preview/board?id=" + id;
const rpc = "**/edgeatlas.v1.CatalogueService/GetVariant";
async function fit(page: Page) {
  const clipped = await page.evaluate(() =>
    [
      ...document.querySelectorAll(
        "body,main,button,a,h1,h2,table,dialog[open],input",
      ),
    ]
      .filter((node) => {
        const r = node.getBoundingClientRect();
        return (
          r.width > 0 &&
          !node.matches(".skip") &&
          (r.left < -1 ||
            r.right > innerWidth + 1 ||
            node.scrollWidth > node.clientWidth + 2)
        );
      })
      .map((e) => e.outerHTML.slice(0, 90)),
  );
  expect(clipped).toEqual([]);
}
for (const [width, height] of [
  [360, 800],
  [768, 1024],
  [1440, 900],
])
  for (const theme of ["light", "dark"]) {
    test("P4-T01 " + width + " " + theme, async ({ page, browserName }) => {
      const errors: string[] = [];
      page.on("pageerror", (e) => errors.push(e.message));
      await page.setViewportSize({ width, height });
      await page.goto("/");
      if (theme === "dark") {
        await page.getByRole("button", { name: "Use dark theme" }).click();
        await expect(page.locator("html")).toHaveAttribute(
          "data-theme",
          "dark",
        );
        await page.reload();
        await expect(
          page.getByRole("button", { name: "Use light theme" }),
        ).toBeVisible();
      }
      await fit(page);
      if (browserName === "chromium" && process.env.P4_CAPTURE && width !== 768)
        await page.screenshot({
          path: process.env.P4_CAPTURE + "/" + width + "-" + theme + ".png",
          fullPage: true,
        });
      await page.getByRole("link", { name: "Explore samples" }).click();
      await expect(page.locator(".sample")).toHaveCount(5);
      await fit(page);
      await page.getByRole("button", { name: "Filters" }).click();
      await expect(page.getByRole("dialog")).toBeVisible();
      await fit(page);
      await page.getByLabel("Single-board computers").check();
      await page.getByText("Apply filters").click();
      await expect(page.locator(".sample")).toHaveCount(1);
      await page.locator(".sample").click();
      await expect(
        page.getByRole("heading", { name: "Model 1" }),
      ).toBeVisible();
      await expect(page.getByText(/19999.9901/)).toBeVisible();
      await expect(page.getByRole("table")).toContainText("8,589,934,592");
      await fit(page);
      await page
        .getByRole("main")
        .getByRole("button", { name: "Compare" })
        .click();
      await expect(page.getByRole("status")).toContainText("added");
      await page.locator(".tray").click();
      await expect(page.getByRole("dialog")).toContainText("Model 1");
      await fit(page);
      await page.getByText("Clear all").click();
      await page.keyboard.press("Escape");
      await expect(page.locator(".tray")).toContainText("0");
      expect(errors).toEqual([]);
    });
  }
test("P4-T02 keyboard", async ({ page }) => {
  await page.goto("/samples");
  await expect(page.locator(".sample")).toHaveCount(5);
  const key = (key: string) => page.keyboard.press(key);
  const tabTo = async (target: ReturnType<Page["locator"]>) => {
    for (let n = 0; n < 14; n++) {
      await key("Tab");
      if (await target.evaluate((el) => el === document.activeElement)) break;
    }
    await expect(target).toBeFocused();
    await expect(target).toHaveCSS("outline-style", "solid");
  };
  await tabTo(page.locator("nav a").first());
  const tray = page.locator(".tray");
  await tabTo(tray);
  await key("Enter");
  await expect(page.getByRole("button", { name: "Close" })).toBeFocused();
  await key("Escape");
  await expect(tray).toBeFocused();
  const filter = page.getByRole("button", { name: "Filters" });
  await tabTo(filter);
  await key("Enter");
  await tabTo(page.getByRole("radio", { name: "All classes" }));
  await key("ArrowDown");
  await key("Escape");
  await expect(filter).toBeFocused();
  await tabTo(page.locator(".sample").first());
  await key("Enter");
  await expect(
    page.getByRole("table", { name: "Memory capacity (bytes)" }),
  ).toBeVisible();
  await expect(
    page.getByRole("cell", { name: "0", exact: true }),
  ).toBeVisible();
  await expect(page.getByRole("cell", { name: "Unavailable" })).toHaveCount(3);
});
test("P4-T03 shared lookup and supersession", async ({ page }) => {
  let requests = 0,
    ready!: () => void,
    release!: () => void,
    completed!: () => void;
  const blocked = new Promise<void>((r) => (ready = r)),
    gate = new Promise<void>((r) => (release = r)),
    late = new Promise<void>((r) => (completed = r));
  await page.route(rpc, async (route) => {
    if (!route.request().postData()?.includes(id)) return route.continue();
    requests++;
    const response = await route.fetch();
    ready();
    await gate;
    try {
      await route.fulfill({ response });
    } finally {
      completed();
    }
  });
  await page.goto(url);
  await blocked;
  await expect(page.locator(".skeleton")).toBeVisible();
  await page.getByRole("link", { name: "Model 2" }).click();
  await expect(page.locator("h1")).toHaveText("Model 2");
  release();
  await late;
  await expect(page.locator("h1")).toHaveText("Model 2");
  await expect(page.getByText(/Memory data unavailable/)).toBeVisible();
  expect(requests).toBe(1);
});
test("P4-T04 freshness, failure and recovery", async ({ page, context }) => {
  const now = Date.UTC(2026, 11, 1);
  await page.clock.setFixedTime(now);
  let calls = 0,
    mode = "real",
    release!: () => void;
  const gate = new Promise<void>((r) => (release = r));
  await page.route(rpc, async (route) => {
    if (!route.request().postData()?.includes(id)) return route.continue();
    calls++;
    if (mode === "delay") await gate;
    if (mode === "empty") return route.fulfill({ json: {} });
    if (mode === "error" || mode === "denied")
      return route.fulfill({
        status: mode === "error" ? 503 : 403,
        json: { code: mode === "error" ? "unavailable" : "permission_denied" },
      });
    return route.continue();
  });
  const model = page.locator("h1");
  const switchBack = async () => {
    await page.getByRole("link", { name: "Model 2" }).click();
    await expect(model).toHaveText("Model 2");
    await page.getByRole("link", { name: "Model 1" }).click();
    await expect(model).toHaveText("Model 1");
  };
  await page.goto(url);
  await expect(model).toHaveText("Model 1");
  await page.clock.setFixedTime(now + 60000);
  await switchBack();
  expect(calls).toBe(1);
  mode = "delay";
  await page.clock.setFixedTime(now + 960000);
  await switchBack();
  await expect(page.getByText(/Refreshing sample/)).toBeVisible();
  await expect(page.getByRole("table")).toBeVisible();
  expect(calls).toBe(2);
  release();
  await expect(page.getByText(/Refreshing sample/)).toHaveCount(0);
  mode = "error";
  await page.getByRole("button", { name: "Refresh sample" }).click();
  await expect(page.getByRole("alert")).toContainText("Could not load");
  mode = "empty";
  await page.getByText("Retry").click();
  await expect(page.getByRole("alert")).toContainText("No sample data");
  mode = "real";
  await page.getByText("Retry").click();
  await expect(model).toHaveText("Model 1");
  await context.setOffline(true);
  await page.getByRole("button", { name: "Refresh sample" }).click();
  await expect(page.getByRole("alert")).toContainText("offline");
  await context.setOffline(false);
  await expect(page.getByRole("alert")).toHaveCount(0);
  await expect(page.getByRole("table")).toBeVisible();
  mode = "denied";
  await page.getByRole("button", { name: "Refresh sample" }).click();
  await expect(page.getByRole("alert")).toContainText("Access denied");
  await expect(page.getByRole("table")).toHaveCount(0);
});
test("P4-T05 deep link and fallback", async ({ page, request }) => {
  await page.goto(url);
  await expect(page.getByRole("table")).toBeVisible();
  await page.reload();
  await expect(page.getByRole("table")).toBeVisible();
  for (const path of ["/rpc/bad", "/_app/missing.js", "/missing.png"]) {
    const res = await request.get(path);
    expect(res.status()).toBe(404);
    expect(await res.text()).not.toMatch(/<!doctype|<html/i);
  }
});
