import type { ReactElement } from "react";

import { ViewTab, ViewTabGroup } from "../features/tracking/overview-views.tsx";
import type { TimerViewMode } from "../features/tracking/timer-view-mode.ts";
import { FORK_TIMER_VIEWS } from "./timer-view.ts";

/* The timer view switcher, limited to the fork's views; hidden when only one is left. */
export function ForkViewTabs({
  label,
  onSelect,
  view,
}: {
  label: string;
  onSelect: (view: TimerViewMode) => void;
  view: TimerViewMode;
}): ReactElement | null {
  if (FORK_TIMER_VIEWS.length < 2) return null;
  return (
    <ViewTabGroup label={label} onSelect={onSelect} options={FORK_TIMER_VIEWS} value={view}>
      {FORK_TIMER_VIEWS.map((target) => (
        <ViewTab currentView={view} key={target} onSelect={onSelect} targetView={target} />
      ))}
    </ViewTabGroup>
  );
}
