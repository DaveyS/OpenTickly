import type { TimerViewMode } from "../features/tracking/timer-view-mode.ts";

/*
 * Fork setting: the timer page views this fork offers, first one is the default.
 * Only the list view is used, so the view switcher is hidden and a stored
 * calendar or timesheet preference falls back to the list.
 */
export const FORK_TIMER_VIEWS: TimerViewMode[] = ["list"];

export function forkTimerView(view: TimerViewMode): TimerViewMode {
  return FORK_TIMER_VIEWS.includes(view) ? view : FORK_TIMER_VIEWS[0];
}
