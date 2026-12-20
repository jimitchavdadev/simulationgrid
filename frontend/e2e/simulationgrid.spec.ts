import { expect, test } from "@playwright/test";

test("SimulationGrid schedules experiment and renders run result", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "SimulationGrid" })).toBeVisible();
  await page.getByPlaceholder("Experiment Name").fill("E2E Rotor CFD Sweep");
  await page.getByRole("button", { name: "Launch Simulation Job" }).click();
  await expect(page.getByTestId("status-msg")).toContainText("completed on");
  await expect(page.getByText("E2E Rotor CFD Sweep").first()).toBeVisible();
});
