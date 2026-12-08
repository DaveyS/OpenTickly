import { act, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

import { useTimerViewStore } from "../features/tracking/store/timer-view-store.ts";
import { ManualEntryComposer } from "./ManualEntryComposer.tsx";

const TIMEZONE = "Europe/Amsterdam";

function typeDuration(value: string) {
  const input = screen.getByTestId("manual-duration");
  fireEvent.focus(input);
  fireEvent.change(input, { target: { value } });
  fireEvent.keyDown(input, { key: "Enter" });
}

describe("manual entry bar (fork)", () => {
  beforeEach(() => {
    useTimerViewStore.setState({
      draftBillable: true,
      draftDescription: "Website: new design",
      draftProjectId: 42,
      draftTagIds: [3],
      draftTaskId: 9,
    });
  });

  afterEach(() => {
    useTimerViewStore.getState().clearDraft();
  });

  it("shows one date and the duration, no clock times", () => {
    render(<ManualEntryComposer onAddTimeEntry={vi.fn()} timezone={TIMEZONE} />);

    expect(screen.queryByTestId("manual-start-time")).toBeNull();
    expect(screen.queryByTestId("manual-stop-time")).toBeNull();
    expect(screen.queryByTestId("manual-arrow-separator")).toBeNull();
    expect(screen.getByTestId("manual-date-button")).toBeVisible();
    expect(screen.getByTestId("manual-duration")).toBeVisible();
  });

  it("uses theme colours in the bar, so the duration stays readable in the light theme", () => {
    render(<ManualEntryComposer onAddTimeEntry={vi.fn()} timezone={TIMEZONE} />);

    for (const testId of ["manual-duration", "manual-date-button"]) {
      const classes = screen.getByTestId(testId).className;
      expect(classes).not.toMatch(/(text|border)-white/);
    }
    expect(screen.getByTestId("manual-duration").className).toContain(
      "focus:text-[var(--track-text)]",
    );
  });

  it("empties the bar right away, without waiting for the server", () => {
    const add = vi.fn().mockReturnValue(new Promise(() => {}));
    render(<ManualEntryComposer onAddTimeEntry={add} timezone={TIMEZONE} />);

    typeDuration("1:00");

    expect(add).toHaveBeenCalledTimes(1);
    const draft = useTimerViewStore.getState();
    expect(draft.draftDescription).toBe("");
    expect(draft.draftProjectId).toBeNull();
    expect(draft.draftTaskId).toBeNull();
    expect(draft.draftTagIds).toEqual([]);
    expect(draft.draftBillable).toBe(false);
    expect(screen.getByTestId("manual-duration")).toHaveValue("0:00:00");
    expect(screen.getByTestId("manual-add-button")).toBeDisabled();
  });

  it("puts description, project, task, tags and billable back when saving fails", async () => {
    const add = vi.fn().mockRejectedValue(new Error("offline"));
    render(<ManualEntryComposer onAddTimeEntry={add} timezone={TIMEZONE} />);

    typeDuration("1:00");
    await act(async () => {});

    const draft = useTimerViewStore.getState();
    expect(draft.draftDescription).toBe("Website: new design");
    expect(draft.draftProjectId).toBe(42);
    expect(draft.draftTaskId).toBe(9);
    expect(draft.draftTagIds).toEqual([3]);
    expect(draft.draftBillable).toBe(true);
  });

  it("does not overwrite the next entry the user already started when an earlier save fails", async () => {
    let fail: (error: Error) => void = () => {};
    const add = vi.fn().mockReturnValue(
      new Promise((_, reject) => {
        fail = reject;
      }),
    );
    render(<ManualEntryComposer onAddTimeEntry={add} timezone={TIMEZONE} />);

    typeDuration("1:00");
    useTimerViewStore.getState().setDraftDescription("Next entry");
    await act(async () => {
      fail(new Error("offline"));
    });

    expect(useTimerViewStore.getState().draftDescription).toBe("Next entry");
  });

  it("ends an entry on another day at the same moment of that day", () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date("2026-12-07T10:00:30Z"));
    try {
      const add = vi.fn().mockResolvedValue({});
      render(<ManualEntryComposer onAddTimeEntry={add} timezone={TIMEZONE} />);

      fireEvent.click(screen.getByTestId("manual-date-button"));
      fireEvent.click(screen.getByRole("button", { name: "December 6, 2026" }));
      typeDuration("30");

      expect(add).toHaveBeenCalledWith(
        new Date("2026-12-06T09:30:00Z"),
        new Date("2026-12-06T10:00:00Z"),
      );
    } finally {
      vi.useRealTimers();
    }
  });
});
