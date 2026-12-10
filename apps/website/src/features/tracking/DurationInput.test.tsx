import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vite-plus/test";

import { DurationInput } from "./DurationInput.tsx";

function renderInput(seconds: number, display: string) {
  const onCommit = vi.fn();
  render(
    <DurationInput
      borderClassName=""
      className=""
      display={display}
      onCommit={onCommit}
      seconds={seconds}
      testId="duration"
    />,
  );
  return { input: screen.getByTestId("duration"), onCommit };
}

describe("DurationInput focus", () => {
  it("empties the field on focus and shows the current duration as placeholder", () => {
    const { input } = renderInput(0, "0:00:00");

    expect(input).toHaveValue("0:00:00");
    fireEvent.focus(input);

    expect(input).toHaveValue("");
    expect(input).toHaveAttribute("placeholder", "0:00:00");
  });

  it("commits what was typed into the emptied field", () => {
    const { input, onCommit } = renderInput(0, "0:00:00");

    fireEvent.focus(input);
    fireEvent.change(input, { target: { value: "15" } });
    fireEvent.keyDown(input, { key: "Enter" });

    expect(onCommit).toHaveBeenCalledWith(15 * 60, "enter");
  });

  it("keeps the current duration when the field is left empty", () => {
    const { input, onCommit } = renderInput(30 * 60, "0:30:00");

    fireEvent.focus(input);
    fireEvent.blur(input);

    expect(onCommit).not.toHaveBeenCalled();
    expect(input).toHaveValue("0:30:00");
    expect(input).toHaveAttribute("aria-invalid", "false");
  });

  it("treats Enter on the empty field as the unchanged duration", () => {
    const { input, onCommit } = renderInput(30 * 60, "0:30:00");

    fireEvent.focus(input);
    fireEvent.keyDown(input, { key: "Enter" });

    expect(onCommit).toHaveBeenCalledWith(30 * 60, "enter");
    expect(input).toHaveAttribute("aria-invalid", "false");
  });

  it("does nothing on Enter when the field is empty and the duration is zero", () => {
    const { input, onCommit } = renderInput(0, "0:00:00");

    fireEvent.focus(input);
    fireEvent.keyDown(input, { key: "Enter" });

    expect(onCommit).not.toHaveBeenCalled();
    expect(input).toHaveAttribute("aria-invalid", "false");
  });
});
