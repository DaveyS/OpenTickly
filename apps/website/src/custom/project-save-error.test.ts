import { describe, expect, it } from "vite-plus/test";

import { WebApiError } from "../shared/api/web-client.ts";
import { projectSaveErrorMessage } from "./project-save-error.ts";

const TAKEN = "Project name already exists";

describe("project save error message (fork)", () => {
  it("explains the bare 400 the backend sends for a duplicate name", () => {
    const err = new WebApiError("Bad Request", 400, { message: "Bad Request" });
    expect(projectSaveErrorMessage(err, TAKEN)).toBe(TAKEN);
  });

  it("keeps specific server messages", () => {
    const err = new WebApiError("Forbidden", 403, { message: "Only admins may create projects" });
    expect(projectSaveErrorMessage(err, TAKEN)).toBe("Only admins may create projects");
  });

  it("falls back to the name message for non-API errors, like upstream", () => {
    expect(projectSaveErrorMessage(new Error("boom"), TAKEN)).toBe(TAKEN);
  });
});
