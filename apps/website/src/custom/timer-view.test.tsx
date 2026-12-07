import { fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vite-plus/test";

import { useTimerViewStore } from "../features/tracking/store/timer-view-store.ts";
import { ForkViewTabs } from "./ForkViewTabs.tsx";
import { TimerInputModeToggle } from "./TimerInputModeToggle.tsx";
import { FORK_TIMER_VIEWS, forkTimerView } from "./timer-view.ts";

describe("timer page views (fork)", () => {
  afterEach(() => {
    useTimerViewStore.setState({ timerInputMode: "automatic" });
  });

  it("offers only the list view", () => {
    expect(FORK_TIMER_VIEWS).toEqual(["list"]);
    expect(forkTimerView("calendar")).toBe("list");
    expect(forkTimerView("timesheet")).toBe("list");
    expect(forkTimerView("list")).toBe("list");
  });

  it("keeps the store on the list view", () => {
    expect(useTimerViewStore.getState().view).toBe("list");
    useTimerViewStore.getState().setView("calendar");
    expect(useTimerViewStore.getState().view).toBe("list");
  });

  it("hides the view switcher when one view is left", () => {
    const onSelect = vi.fn();
    const { container } = render(<ForkViewTabs label="View" onSelect={onSelect} view="list" />);
    expect(container).toBeEmptyDOMElement();
  });

  it("toggles between timer and manual mode", () => {
    render(<TimerInputModeToggle />);
    const toggle = screen.getByTestId("timer-input-mode-toggle");
    expect(toggle).toHaveAttribute("aria-label", "Switch to manual mode");

    fireEvent.click(toggle);
    expect(useTimerViewStore.getState().timerInputMode).toBe("manual");
    expect(toggle).toHaveAttribute("aria-label", "Switch to timer mode");

    fireEvent.click(toggle);
    expect(useTimerViewStore.getState().timerInputMode).toBe("automatic");
  });
});
