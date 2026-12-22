// @vitest-environment jsdom
import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vite-plus/test";

import { ListRowProjectPicker } from "../features/tracking/list-view-inline-editors.tsx";

/*
 * Fork: the project label in the list uses the free width of the row instead
 * of upstream's fixed 260px, so "drbrowns.nl" and "drbrowns.be" stay apart.
 * jsdom has no layout, so this guards the classes that decide the width.
 */
describe("project label in the timer list", () => {
  function renderLabel() {
    render(
      <ListRowProjectPicker
        entry={{ id: 1, description: "Banner", project_id: 7 }}
        projects={[
          {
            id: 7,
            name: "drbrowns.nl",
            color: "#0b83d9",
            clientName: "Happy Kids Boutique B.V.",
          } as never,
        ]}
        workspaceName="Default"
      />,
    );
    return screen.getByRole("button", { name: "Change project for Banner" });
  }

  it("may grow with the row instead of stopping at a fixed width", () => {
    const button = renderLabel();
    expect(button.className).not.toContain("max-w-[260px]");
    expect(button.className).toContain("max-w-full");
    expect(button.parentElement?.className).toContain("max-w-[max(260px,60%)]");
  });

  it("cuts off the client before the project when the row is too narrow", () => {
    renderLabel();
    expect(screen.getByText("drbrowns.nl").className).not.toContain("shrink-[9999]");
    expect(screen.getByText("Happy Kids Boutique B.V.").parentElement?.className).toContain(
      "shrink-[9999]",
    );
  });
});
