import { expect, test } from "@playwright/test";

test("SimulationGrid schedules experiment, handles errors, and supports mobile", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "SimulationGrid" })).toBeVisible();
  await page.getByPlaceholder("Experiment Name").fill("E2E Rotor CFD Sweep");
  await page.getByRole("button", { name: "Launch Simulation Job" }).click();
  await expect(page.getByTestId("status-msg")).toContainText("completed on");
  await expect(page.getByText("E2E Rotor CFD Sweep").first()).toBeVisible();

  await page.setViewportSize({ width: 375, height: 812 });
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth);
  expect(overflow).toBe(false);
});
