import type { ReactElement } from "react";
import { Timer } from "lucide-react";

import { useTimerViewStore } from "../features/tracking/store/timer-view-store.ts";
import { ManualModeIcon } from "../shared/ui/icons.tsx";

/*
 * Switch between the running timer and manual entry (start, stop, typed duration).
 * Upstream removed this button in bc6975da; the fork brings it back.
 */
export function TimerInputModeToggle(): ReactElement {
  const timerInputMode = useTimerViewStore((s) => s.timerInputMode);
  const setTimerInputMode = useTimerViewStore((s) => s.setTimerInputMode);
  const isManual = timerInputMode === "manual";
  const label = isManual ? "Switch to timer mode" : "Switch to manual mode";
  return (
    <button
      aria-label={label}
      aria-pressed={isManual}
      className="flex size-7 shrink-0 items-center justify-center rounded text-[var(--track-text-muted)] transition hover:bg-[var(--track-row-hover)] hover:text-white"
      data-testid="timer-input-mode-toggle"
      onClick={() => setTimerInputMode(isManual ? "automatic" : "manual")}
      title={label}
      type="button"
    >
      {isManual ? <Timer className="size-3.5" /> : <ManualModeIcon className="size-3.5" />}
    </button>
  );
}
