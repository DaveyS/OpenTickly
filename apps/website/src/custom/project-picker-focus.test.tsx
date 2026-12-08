import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vite-plus/test";

import { ListRowProjectPicker } from "../features/tracking/list-view-inline-editors.tsx";
import { TimerBarProjectPicker } from "../features/tracking/TimerBarProjectPicker.tsx";

const projects = [
  { color: "#c7af14", id: 1, name: "Uitblinkers.ai" },
  { color: "#2da608", id: 2, name: "PartnerPete" },
];

function searchField(): HTMLElement {
  return screen.getByTestId("bulk-edit-project-picker").querySelector("input") as HTMLElement;
}

describe("project picker search focus (fork)", () => {
  it("focuses the search field when a list row's project picker opens, so typing searches", () => {
    render(
      <>
        <ListRowProjectPicker
          entry={{ description: "Design", id: 5 }}
          onProjectChange={vi.fn()}
          projects={projects}
          workspaceName="Workspace"
        />
        <button type="button">outside</button>
      </>,
    );

    fireEvent.click(screen.getByRole("button", { name: "Add a project" }));

    expect(searchField()).toHaveFocus();
    fireEvent.change(searchField(), { target: { value: "partner" } });
    expect(screen.getByText("PartnerPete")).toBeVisible();
    expect(screen.queryByText("Uitblinkers.ai")).toBeNull();
  });

  it("still closes the list row picker when focus leaves the search field", () => {
    render(
      <>
        <ListRowProjectPicker
          entry={{ description: "Design", id: 5 }}
          onProjectChange={vi.fn()}
          projects={projects}
          workspaceName="Workspace"
        />
        <button type="button">outside</button>
      </>,
    );

    fireEvent.click(screen.getByRole("button", { name: "Add a project" }));
    fireEvent.blur(searchField(), {
      relatedTarget: screen.getByRole("button", { name: "outside" }),
    });

    expect(screen.queryByTestId("bulk-edit-project-picker")).toBeNull();
  });

  it("focuses the search field in the timer bar's project picker and closes when focus leaves", () => {
    render(
      <>
        <TimerBarProjectPicker
          draftProjectId={null}
          draftTaskId={null}
          onProjectSelect={vi.fn()}
          onTaskSelect={vi.fn()}
          projectOptions={projects}
          runningEntry={null}
          tasks={[]}
          workspaceName="Workspace"
        />
        <button type="button">outside</button>
      </>,
    );

    fireEvent.click(screen.getByRole("button", { name: "Add a project" }));
    expect(searchField()).toHaveFocus();

    fireEvent.blur(searchField(), {
      relatedTarget: screen.getByRole("button", { name: "outside" }),
    });
    expect(screen.queryByTestId("bulk-edit-project-picker")).toBeNull();
  });
});
