import { expect, test } from "@playwright/test";

import {
  createProjectForWorkspace,
  createTimeEntryForWorkspace,
  loginE2eUser,
  registerE2eUser,
} from "./fixtures/e2e-auth.ts";

/*
 * Fork feature (custom:): opening the project picker on a list row puts the
 * cursor in its search field, so the user can type right away.
 */

test("Given an entry without a project, when the user clicks its project icon and types, then the picker filters and the picked project is set", async ({
  page,
}) => {
  const email = `picker-focus-${test.info().workerIndex}-${Date.now()}@example.com`;
  const password = "secret-pass";

  await registerE2eUser(page, test.info(), { email, fullName: "Picker Focus User", password });
  await page.context().clearCookies();
  const session = await loginE2eUser(page, test.info(), { email, password });
  const workspaceId = session.currentWorkspaceId;

  await createProjectForWorkspace(page, { name: "Uitblinkers", workspaceId });
  await createProjectForWorkspace(page, { name: "PartnerPete", workspaceId });
  const today = new Date().toISOString().slice(0, 10);
  await createTimeEntryForWorkspace(page, {
    description: "Picker focus entry",
    start: `${today}T00:10:00Z`,
    stop: `${today}T00:40:00Z`,
    workspaceId,
  });

  await page.goto("/timer");
  await expect(page.getByTestId("tracking-timer-page")).toBeVisible();
  const listView = page.getByTestId("timer-list-view");
  await expect(listView.getByText("Picker focus entry")).toBeVisible();

  await listView.getByRole("button", { name: "Add a project" }).first().click();
  const picker = listView.getByTestId("bulk-edit-project-picker");
  await expect(picker.getByRole("textbox")).toBeFocused();

  await page.keyboard.type("partner");
  await expect(picker.getByText("PartnerPete")).toBeVisible();
  await expect(picker.getByText("Uitblinkers")).toHaveCount(0);

  await picker.getByText("PartnerPete").click();
  await expect(picker).toHaveCount(0);
  await expect(
    listView.getByRole("button", { name: "Change project for Picker focus entry" }),
  ).toContainText("PartnerPete");
});
