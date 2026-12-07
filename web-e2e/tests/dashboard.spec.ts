import { expect, test } from "@playwright/test";

test("dashboard lists the user's projects", async ({ page }) => {
  await page.goto("/dashboard");
  await expect(page.getByRole("heading", { name: "Your projects" })).toBeVisible();
  await expect(page.getByText("Website relaunch")).toBeVisible();
  await expect(page.getByText("Q3 hiring")).toBeVisible();
});
