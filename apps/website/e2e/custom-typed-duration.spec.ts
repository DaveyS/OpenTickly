import { expect, test } from "@playwright/test";

import { createTimeEntryForWorkspace, loginE2eUser, registerE2eUser } from "./fixtures/e2e-auth.ts";
import { expectedDuration } from "./fixtures/e2e-format.ts";

/*
 * Fork features (custom:): durations can be typed instead of set through
 * start and stop times, in the entry editor and in the manual entry bar;
 * the timer bar has a manual mode toggle and empties after an added entry;
 * the timer page only shows the list and shows no clock times.
 */

const ENTRY_DESCRIPTION = "Typed duration entry";

test.describe("Story: type a duration instead of start and stop times", () => {
  let workspaceId: number;

  test.beforeEach(async ({ page }) => {
    const email = `typed-duration-${test.info().workerIndex}-${Date.now()}@example.com`;
    const password = "secret-pass";

    await registerE2eUser(page, test.info(), {
      email,
      fullName: "Typed Duration User",
      password,
    });

    await page.context().clearCookies();
    const session = await loginE2eUser(page, test.info(), { email, password });
    workspaceId = session.currentWorkspaceId;
  });

  test("Given a stopped entry, when the user types 25m as its duration in the editor and saves, then the list shows 0:25:00", async ({
    page,
  }) => {
    const today = new Date().toISOString().slice(0, 10);
    await createTimeEntryForWorkspace(page, {
      description: ENTRY_DESCRIPTION,
      start: `${today}T10:00:00Z`,
      stop: `${today}T10:30:00Z`,
      workspaceId,
    });

    await page.reload();
    await expect(page.getByTestId("tracking-timer-page")).toBeVisible();
    await expect(page.getByRole("radio", { name: "Calendar" })).toHaveCount(0);
    await expect(page.getByRole("radio", { name: "Timesheet" })).toHaveCount(0);
    const listView = page.getByTestId("timer-list-view");
    await expect(listView.getByText(ENTRY_DESCRIPTION)).toBeVisible();
    await expect(listView.getByText(expectedDuration(30 * 60)).first()).toBeVisible();

    await page
      .getByRole("button", { name: `Edit ${ENTRY_DESCRIPTION}` })
      .first()
      .click();
    const dialog = page.getByTestId("time-entry-editor-dialog");
    await expect(dialog).toBeVisible();

    const durationInput = dialog.getByTestId("time-entry-editor-duration-input");
    await expect(durationInput).toHaveValue(expectedDuration(30 * 60));
    await durationInput.fill("25m");
    await durationInput.press("Enter");
    await expect(durationInput).toHaveValue(expectedDuration(25 * 60));

    const saveResponse = page.waitForResponse(
      (resp) => resp.url().includes("/time_entries/") && resp.request().method() === "PUT",
    );
    await dialog.getByRole("button", { name: "Save" }).click();
    await saveResponse;
    await expect(dialog).not.toBeVisible();

    await expect(listView.getByText(expectedDuration(25 * 60)).first()).toBeVisible();
  });

  test("Given the user switches the bar to manual mode, when they types a description, then 10m in the duration field and presses Enter, then a 10-minute entry ending now is created", async ({
    page,
  }) => {
    await page.goto("/timer");
    await expect(page.getByTestId("tracking-timer-page")).toBeVisible();
    await page.getByRole("button", { name: "Switch to manual mode" }).click();
    await expect(page.getByTestId("manual-mode-composer")).toBeVisible();

    const listView = page.getByTestId("timer-list-view");

    const createResponse = page.waitForResponse(
      (resp) => resp.url().includes("/time_entries") && resp.request().method() === "POST",
    );
    await page.getByPlaceholder("What are you working on?").fill("Typed in the bar");
    const durationInput = page.getByTestId("manual-duration");
    // A click empties the field, so typing never lands between the zeros of 0:00:00.
    await durationInput.click();
    await expect(durationInput).toHaveValue("");
    await page.keyboard.type("10m");
    await durationInput.press("Enter");
    const created = await (await createResponse).json();

    expect(created.description).toBe("Typed in the bar");
    expect(created.duration).toBe(600);
    expect(Math.abs(Date.parse(created.stop) - Date.now())).toBeLessThan(2 * 60_000);
    await expect(listView.getByText(expectedDuration(10 * 60)).first()).toBeVisible();

    // The bar starts over for the next entry, and no clock times are shown.
    await expect(page.getByPlaceholder("What are you working on?")).toHaveValue("");
    await expect(durationInput).toHaveValue(expectedDuration(0));
    await expect(page.getByTestId("manual-start-time")).toHaveCount(0);
    await expect(page.getByTestId("manual-stop-time")).toHaveCount(0);
    await expect(listView.getByText(/\d{1,2}:\d{2}\s?(AM|PM)?\s–\s/)).toHaveCount(0);
  });
});
