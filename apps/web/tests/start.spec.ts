import { test, expect } from "@playwright/test";
test("startup", async ({ page }) => {
  await page.goto("/");
  await expect(
    page.getByRole("link", { name: "EdgeAtlas home" }),
  ).toBeVisible();
  await expect(
    page.getByRole("heading", { name: /Find the right/ }),
  ).toBeVisible();
  await page
    .getByRole("main")
    .getByRole("link", { name: "Find a board" })
    .click();
  await page.getByRole("link", { name: /Single-board computers/ }).click();
  await expect(page).toHaveURL(/explore\?class=sbc/);
  await expect(
    page.getByRole("heading", { name: "Explore boards" }),
  ).toBeVisible();
  await page.goto("/samples?class=sbc");
  await expect(page.locator(".sample")).toHaveCount(1);
});
