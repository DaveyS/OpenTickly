import { describe, expect, it } from "vite-plus/test";

import { isAppNavigationPath } from "../sw/routing.ts";

describe("service worker leaves the MCP OAuth endpoints to the server (fork)", () => {
  it.each([
    "/oauth/authorize",
    "/oauth/token",
    "/oauth/register",
    "/oauth/revoke",
    "/.well-known/oauth-authorization-server",
    "/.well-known/oauth-protected-resource/mcp",
    "/mcp",
  ])("does not answer a navigation to %s with the app shell", (pathname) => {
    expect(isAppNavigationPath(pathname)).toBe(false);
  });

  it("still serves the consent page from the app", () => {
    expect(isAppNavigationPath("/oauth/consent")).toBe(true);
  });
});
