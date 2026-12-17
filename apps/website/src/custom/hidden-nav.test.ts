import { describe, expect, it } from "vite-plus/test";

import type { SessionBootstrapViewModel } from "../entities/session/session-bootstrap.ts";
import { shellNavigationItems } from "../shared/lib/shell-navigation.ts";
import { HIDDEN_NAV_KEYS, withoutHiddenNavItems } from "./hidden-nav.ts";

const session = {
  currentWorkspace: { id: 7, isAdmin: true },
  user: { isInstanceAdmin: false },
} as unknown as SessionBootstrapViewModel;

function ids(sections: ReturnType<typeof shellNavigationItems>): string[][] {
  return sections.map((section) => section.items.map((item) => item.id));
}

describe("hidden navigation items (fork)", () => {
  it("hides approvals, members, audit log, subscription, goals, import and billable rates from the sidebar", () => {
    expect([...HIDDEN_NAV_KEYS].sort()).toEqual(
      [
        "approvals",
        "auditLog",
        "billableRates",
        "goals",
        "import",
        "members",
        "subscription",
      ].sort(),
    );

    const visible = ids(withoutHiddenNavItems(shellNavigationItems(session, (key) => key))).flat();

    for (const key of HIDDEN_NAV_KEYS) {
      expect(visible).not.toContain(key);
    }
    expect(visible).toEqual(
      expect.arrayContaining(["overview", "timer", "reports", "projects", "tags", "settings"]),
    );
  });

  it("keeps the admin section last, because the shell renders the last section as admin", () => {
    const sections = withoutHiddenNavItems(shellNavigationItems(session, (key) => key));

    expect(sections.at(-1)?.title).toBe("navigation:admin");
    expect(sections.at(-1)?.items.map((item) => item.id)).toEqual(["settings"]);
  });

  it("drops sections that end up empty and keeps the order of the rest", () => {
    const sections = [
      { title: "a", items: [{ id: "approvals", label: "A" }] },
      {
        title: "b",
        items: [
          { id: "timer", label: "T" },
          { id: "members", label: "M" },
          { id: "tags", label: "G" },
        ],
      },
    ];

    expect(withoutHiddenNavItems(sections)).toEqual([
      {
        title: "b",
        items: [
          { id: "timer", label: "T" },
          { id: "tags", label: "G" },
        ],
      },
    ]);
  });
});
