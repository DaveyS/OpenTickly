import { expect, test } from "@playwright/test";

import { loginE2eUser, registerE2eUser } from "./fixtures/e2e-auth.ts";

/*
 * Fork fix (custom:): creating a project with a name that already exists
 * explains why, instead of showing the backend's bare "Bad Request".
 */

test("Given an existing project, when the user creates another project with the same name, then the dialog says the name already exists", async ({
  page,
}) => {
  const email = `name-taken-${test.info().workerIndex}-${Date.now()}@example.com`;
  const password = "secret-pass";
  const projectName = `Taken ${Date.now()}`;

  await registerE2eUser(page, test.info(), { email, fullName: "Name Taken User", password });
  await page.context().clearCookies();
  await loginE2eUser(page, test.info(), { email, password });

  await page.getByRole("link", { name: "Projects" }).click();
  await expect(page.getByTestId("projects-create-button")).toBeVisible();

  const projectForm = page.getByTestId("project-editor-dialog");
  for (const attempt of [1, 2]) {
    await page.getByTestId("projects-create-button").click();
    await projectForm.getByLabel("Project name").fill(projectName);
    await projectForm.getByRole("button", { name: "Create project" }).click();
    if (attempt === 1) {
      await expect(page.getByTestId("projects-list")).toContainText(projectName);
    }
  }

  await expect(page.getByText("Project name already exists")).toBeVisible();
  await expect(page.getByText("Bad Request")).toHaveCount(0);
  await expect(projectForm).toBeVisible();
});
