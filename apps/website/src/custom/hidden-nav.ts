import type { ShellNavigationSection } from "../shared/lib/shell-navigation.ts";

// Sidebar items hidden in this fork. Keys match the nav item ids in shell-navigation.ts.
// This only hides menu entries: the pages stay reachable by URL.
// Never hide "settings": the shell renders the last section as the admin section.
export const HIDDEN_NAV_KEYS: ReadonlySet<string> = new Set([
  "approvals",
  "members",
  "auditLog",
  "subscription",
  "goals",
  "import",
  "billableRates",
]);

/** Removes hidden items and drops sections that end up empty. */
export function withoutHiddenNavItems(
  sections: ShellNavigationSection[],
): ShellNavigationSection[] {
  return sections
    .map((section) => ({
      ...section,
      items: section.items.filter((item) => !HIDDEN_NAV_KEYS.has(item.id)),
    }))
    .filter((section) => section.items.length > 0);
}
